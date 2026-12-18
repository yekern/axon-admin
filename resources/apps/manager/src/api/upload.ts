import axios from "axios";
import { get, post, upload } from "@/utils/request";
import { errText, errorMessage, isOk } from "@/utils/result";
import { sha256File } from "@/utils/fileHash";
import type { ApiEnvelope } from "@/types/api";

export type UploadResult = {
  success: boolean;
  data: {
    id: number | string; // 文件ID
    url: string; // 文件URL(原图)
    /** 以下派生字段仅 getFileInfo(GET attachment/url)返回;上传响应不带,可能缺失或为空串(空=回退 url) */
    width?: number; // 图片原始宽(px);0=非图片/未知
    height?: number; // 图片原始高(px);0=非图片/未知
    thumb_url?: string; // 缩略图变体 URL
    preview_url?: string; // 预览图变体 URL
    /** public=直链 / private=仅临时签名地址(URL 30 分钟后过期,需要重新获取) */
    visibility?: "public" | "private";
  };
};

/** 服务端上传策略(GET /admin/api/attachment/upload-config) */
export type UploadConfig = {
  /** 单文件硬上限(字节)= min(渠道配置, 框架上限) */
  max_size: number;
  /** 超过该大小改用分片上传;同时是单片大小上限(字节) */
  chunk_size: number;
  /** 分片数上限 */
  max_chunks: number;
  /** 允许的扩展名白名单(小写含点);空数组=不限制 */
  allowed_types: string[];
  /** 当前存储驱动支持预签名直传(云存储);false=走服务端上传/分片 */
  direct_upload: boolean;
};

/** 预签名直传描述(服务端签名,前端按 method/url/headers 把文件字节直接发给存储服务) */
export type DirectUploadInfo = {
  method: "PUT" | "POST";
  url: string;
  key: string;
  expires_at: number;
  headers?: Record<string, string>;
  fields?: Record<string, string>;
};

export type DirectInitResult = {
  mode: "reuse" | "direct" | "proxy";
  id?: string | number;
  url?: string;
  thumb_url?: string;
  preview_url?: string;
  width?: number;
  height?: number;
  upload?: DirectUploadInfo;
  ticket?: string;
};

export type DirectCompleteResult = {
  id: string;
  url: string;
  thumb_url?: string;
  preview_url?: string;
  width?: number;
  height?: number;
};

/** 配置请求失败时的安全默认:10MB 单文件 / 8MB 分片,不限制类型 */
export const DEFAULT_UPLOAD_CONFIG: UploadConfig = {
  max_size: 10 * 1024 * 1024,
  chunk_size: 8 * 1024 * 1024,
  max_chunks: 2,
  allowed_types: [],
  direct_upload: false
};

/** 上传进度回调(percent 0-100) */
export type UploadProgress = (percent: number) => void;

/** 单分片失败后的额外重试次数(指数退避) */
const CHUNK_RETRY = 2;
/** 重试基础退避(毫秒);第 n 次重试等待 基础 * 2^n */
const RETRY_BASE_DELAY = 500;
/** 重试无意义的内容类错误码(大小/类型/配额/内容不符) */
const NON_RETRYABLE_CODES = new Set([20401, 20402, 20404, 20407]);
/** 分片会话类错误码:merge 可原样重试一次 */
const MERGE_RETRY_CODES = new Set([20405, 20406]);

/** 业务失败(上传策略拦截/分片会话失效等)时抛出的错误,携带原始响应 */
export class UploadError extends Error {
  /** 业务失败响应;网络/HTTP 层错误时为 undefined */
  readonly response?: ApiEnvelope;
  constructor(response: ApiEnvelope) {
    super(response?.message || "upload failed");
    this.name = "UploadError";
    this.response = response;
  }
}

/**
 * 从上传异常提取本地化文案:
 * 业务失败按 `err.<code>` 命中词表(en/ko);网络异常回退 axios message;再兜底调用方文案。
 */
export const uploadErrorMessage = (
  error: unknown,
  fallback: string
): string => {
  const response = (error as UploadError | undefined)?.response;
  if (response) return errText(response, fallback);
  return errorMessage(error, fallback);
};

/** 字节转 MB(保留最多 1 位小数,用于文案展示) */
export const bytesToMb = (bytes: number): number =>
  Math.round((bytes / (1024 * 1024)) * 10) / 10;

/**
 * 模块级配置缓存:并发/重复上传只请求一次。
 *
 * 上传策略是运行期可改的(后台「站点设置 → 存储设置」),不能永久缓存:
 * - 保存存储设置/客户端配置里的 storage.* 键时调用 invalidateUploadConfig 主动失效;
 * - 其它标签页/会话最多等 TTL 后自动重新拉取。
 */
const UPLOAD_CONFIG_TTL_MS = 30_000;
let uploadConfigPromise: Promise<UploadConfig> | null = null;
let uploadConfigFetchedAt = 0;

/** 使上传策略缓存失效:存储设置保存后调用,保证新白名单/限额立即生效 */
export const invalidateUploadConfig = (): void => {
  uploadConfigPromise = null;
  uploadConfigFetchedAt = 0;
};

/**
 * 获取上传策略(短 TTL 的模块级 promise 缓存)。
 * 请求失败或响应结构非法时回退安全默认并清空缓存(下次上传可重试),
 * 保证配置接口不可用不阻断上传。
 */
export const getUploadConfig = (): Promise<UploadConfig> => {
  if (uploadConfigPromise) {
    if (Date.now() - uploadConfigFetchedAt < UPLOAD_CONFIG_TTL_MS) {
      return uploadConfigPromise;
    }
    uploadConfigPromise = null;
  }
  uploadConfigFetchedAt = Date.now();
  uploadConfigPromise = get<ApiEnvelope<UploadConfig>>(
    "attachment/upload-config"
  )
    .then(res => {
      const config = res?.data;
      if (
        res?.success &&
        config &&
        typeof config.max_size === "number" &&
        typeof config.chunk_size === "number"
      ) {
        uploadConfigFetchedAt = Date.now();
        // 服务端契约是空数组=不限制;旧版本可能返回 null,统一归一为 []
        return {
          ...config,
          allowed_types: Array.isArray(config.allowed_types)
            ? config.allowed_types
            : [],
          direct_upload: config.direct_upload === true
        };
      }
      uploadConfigPromise = null;
      uploadConfigFetchedAt = 0;
      return DEFAULT_UPLOAD_CONFIG;
    })
    .catch(() => {
      uploadConfigPromise = null;
      uploadConfigFetchedAt = 0;
      return DEFAULT_UPLOAD_CONFIG;
    });
  return uploadConfigPromise;
};

const delay = (ms: number): Promise<void> => {
  const { promise, resolve } = Promise.withResolvers<void>();
  setTimeout(resolve, ms);
  return promise;
};

/**
 * 上传请求超时(axios 实例默认仅 10s,大文件/慢网必被掐断):
 * 至少 60s,按 100KB/s 的最低吞吐估算,封顶 10 分钟。
 */
const uploadTimeoutFor = (bytes: number): number =>
  Math.min(600000, Math.max(60000, Math.ceil(bytes / 102400) * 1000));

/** merge/abort 请求超时:merge 需给服务端合并时间 */
const MERGE_TIMEOUT = 120000;
const ABORT_TIMEOUT = 15000;

/** 生成分片会话 ID(优先 crypto.randomUUID,非安全上下文降级) */
const createUploadId = (): string => {
  const cryptoObj = globalThis.crypto;
  if (cryptoObj && typeof cryptoObj.randomUUID === "function") {
    return cryptoObj.randomUUID();
  }
  return `u-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`;
};

/** 业务失败响应是否属于「重试无意义」的内容类错误 */
const isNonRetryable = (error: unknown): boolean => {
  const code = (error as UploadError | undefined)?.response?.code;
  return typeof code === "number" && NON_RETRYABLE_CODES.has(code);
};

/** 单文件上传(≤ chunk_size 走此路径,行为与旧版一致) */
const uploadSingleFile = async (
  file: File,
  type: "image" | "file",
  module?: string,
  onProgress?: UploadProgress
): Promise<UploadResult> => {
  const formData = new FormData();
  formData.append("file", file);
  formData.append("type", type);

  const params: Record<string, string> = {};
  if (module) params.module = module;

  const res = await upload<UploadResult>("attachment/upload", formData, {
    // module 必须走 query:multipart part 顺序由客户端决定,后端需在文件落盘前拿到
    params: Object.keys(params).length ? params : undefined,
    timeout: uploadTimeoutFor(file.size),
    onUploadProgress: e => {
      if (onProgress && e.total) {
        onProgress(Math.min(100, Math.round((e.loaded / e.total) * 100)));
      }
    }
  });
  if (!isOk(res)) throw new UploadError(res as unknown as ApiEnvelope);
  return res;
};

/** 上传单个分片(file 走 body,控制字段走 query:upload_id/index/total) */
const uploadChunkPart = (
  uploadId: string,
  index: number,
  total: number,
  blob: Blob
) => {
  const formData = new FormData();
  formData.append("file", blob);

  return upload<ApiEnvelope<{ received: number; total: number }>>(
    "attachment/chunk",
    formData,
    {
      params: { upload_id: uploadId, index, total },
      timeout: uploadTimeoutFor(blob.size)
    }
  );
};

/** 上传单片,失败按指数退避重试(内容类错误不重试) */
const uploadChunkWithRetry = async (
  uploadId: string,
  index: number,
  total: number,
  blob: Blob
) => {
  let lastError: unknown;
  for (let attempt = 0; attempt <= CHUNK_RETRY; attempt++) {
    try {
      const res = await uploadChunkPart(uploadId, index, total, blob);
      if (isOk(res)) return res;
      lastError = new UploadError(res as unknown as ApiEnvelope);
    } catch (error) {
      lastError = error;
    }
    if (isNonRetryable(lastError)) break;
    if (attempt < CHUNK_RETRY) await delay(RETRY_BASE_DELAY * 2 ** attempt);
  }
  throw lastError;
};

/** 合并分片(JSON body);20405/20406 原样重试一次 */
const mergeChunks = async (
  uploadId: string,
  total: number,
  filename: string,
  module?: string
): Promise<UploadResult> => {
  const body: Record<string, unknown> = {
    upload_id: uploadId,
    total,
    filename
  };
  if (module) body.module = module;

  let lastError: unknown;
  for (let attempt = 0; attempt <= 1; attempt++) {
    try {
      const res = await post<UploadResult>("attachment/chunk/merge", body, {
        timeout: MERGE_TIMEOUT
      });
      if (isOk(res)) return res;
      lastError = new UploadError(res as unknown as ApiEnvelope);
    } catch (error) {
      lastError = error;
    }
    const code = (lastError as UploadError | undefined)?.response?.code;
    if (
      attempt === 0 &&
      typeof code === "number" &&
      MERGE_RETRY_CODES.has(code)
    ) {
      await delay(RETRY_BASE_DELAY);
      continue;
    }
    break;
  }
  throw lastError;
};

/** 中断分片会话(幂等;失败不阻塞 UI,由后端过期回收) */
const abortChunkSession = async (uploadId: string): Promise<void> => {
  try {
    await post<ApiEnvelope<{ aborted: boolean }>>(
      "attachment/chunk/abort",
      { upload_id: uploadId },
      { timeout: ABORT_TIMEOUT }
    );
  } catch (error) {
    console.warn("分片会话中断失败,等待后端过期回收:", error);
  }
};

/** 分片上传:顺序切片上传 + merge;任一步最终失败先 abort 再抛错 */
const uploadFileInChunks = async (
  file: File,
  module: string | undefined,
  config: UploadConfig,
  onProgress?: UploadProgress
): Promise<UploadResult> => {
  const chunkSize = config.chunk_size;
  const total = Math.ceil(file.size / chunkSize);
  if (total > config.max_chunks) {
    // 策略自相矛盾时的防御(正常 max_size ≤ chunk_size * max_chunks);
    // 组件侧 beforeUpload 已按 max_size 拦截超限文件,此处仅避免无谓上传
    throw new UploadError({
      success: false,
      code: 20401,
      message: ""
    });
  }

  const uploadId = createUploadId();
  let uploadedBytes = 0;
  try {
    for (let index = 0; index < total; index++) {
      const start = index * chunkSize;
      const blob = file.slice(start, Math.min(start + chunkSize, file.size));
      await uploadChunkWithRetry(uploadId, index, total, blob);
      uploadedBytes += blob.size;
      // 预留 100 给 merge(整体完成后才报满)
      onProgress?.(
        Math.min(99, Math.floor((uploadedBytes / (file.size || 1)) * 100))
      );
    }
    const res = await mergeChunks(uploadId, total, file.name, module);
    onProgress?.(100);
    return res;
  } catch (error) {
    await abortChunkSession(uploadId);
    throw error;
  }
};

/** 直传接口超时:init 只是签名,complete 需要 HEAD 对象,给足 */
const DIRECT_INIT_TIMEOUT = 30000;
const DIRECT_COMPLETE_TIMEOUT = 60000;

/** 直传失败后的兜底清理(票据失效/对象已入库时服务端忽略) */
const abortDirect = async (ticket: string): Promise<void> => {
  try {
    await post<ApiEnvelope<{ aborted: boolean }>>(
      "attachment/direct/abort",
      { ticket },
      { timeout: ABORT_TIMEOUT }
    );
  } catch (error) {
    console.warn("直传对象清理失败,等待过期回收:", error);
  }
};

/**
 * 把文件字节直接发给云存储。**必须用未注入 token 的原始 axios**:
 * 后台 axios 实例会给所有请求加 Authorization,带上后台 token 去对象存储会破坏
 * 预签名(且把令牌发给第三方域名)。
 */
const putDirectObject = async (
  info: DirectUploadInfo,
  file: File,
  onProgress?: UploadProgress
): Promise<void> => {
  const progress = (e: { loaded?: number; total?: number }) => {
    if (onProgress && e.total) {
      onProgress(Math.min(100, Math.round(((e.loaded || 0) / e.total) * 100)));
    }
  };
  if (info.method === "POST" && info.fields) {
    const form = new FormData();
    Object.entries(info.fields).forEach(([k, v]) => form.append(k, v));
    form.append("file", file);
    await axios.request({
      method: "POST",
      url: info.url,
      data: form,
      withCredentials: false,
      timeout: uploadTimeoutFor(file.size),
      onUploadProgress: progress
    });
    return;
  }
  await axios.request({
    method: info.method || "PUT",
    url: info.url,
    data: file,
    headers: info.headers || {},
    withCredentials: false,
    timeout: uploadTimeoutFor(file.size),
    maxBodyLength: Infinity,
    onUploadProgress: progress
  });
};

/** 秒传结果转成上传结果(带上变体字段,图片回显直接可用) */
const reuseResult = (data: DirectInitResult): UploadResult => ({
  success: true,
  data: {
    id: data.id as string,
    url: data.url || "",
    thumb_url: data.thumb_url || "",
    preview_url: data.preview_url || "",
    width: data.width || 0,
    height: data.height || 0
  }
});

/**
 * 上传文件
 * @param file 文件对象
 * @param type 上传类型：'image' | 'file'（仅前端校验语义，后端存储不以此分目录）
 * @param module 业务模块（如 user/avatar），后端按 module/年月日/文件名 存储；空走默认目录
 * @param onProgress 进度回调（0-100）
 *
 * 服务端策略驱动：`file.size <= chunk_size` 走单文件接口；
 * 超过则按 `chunk_size` 顺序分片上传后 merge。业务失败抛 `UploadError`。
 */
export const uploadFile = async (
  file: File,
  type: "image" | "file" = "file",
  module?: string,
  onProgress?: UploadProgress
): Promise<UploadResult> => {
  const config = await getUploadConfig();

  // 1. 内容摘要(秒传去重键):流式读取,大文件不整段进内存;失败不阻断上传(只是不能秒传)
  let hash = "";
  try {
    hash = await sha256File(file, pct => onProgress?.(Math.round(pct * 0.1)));
  } catch (error) {
    console.warn("文件摘要计算失败,跳过秒传:", error);
  }

  // 2. 直传初始化:命中已有附件直接返回;云存储返回预签名地址;本地返回 proxy
  let init: DirectInitResult | null = null;
  try {
    const res = await post<ApiEnvelope<DirectInitResult>>(
      "attachment/direct/init",
      {
        filename: file.name,
        size: file.size,
        hash: hash || undefined,
        module: module || undefined
      },
      { timeout: DIRECT_INIT_TIMEOUT }
    );
    if (!isOk(res)) throw new UploadError(res as unknown as ApiEnvelope);
    init = res.data || null;
  } catch (error) {
    // 策略拒绝(类型/大小/限流/配额)直接抛;网络类异常回退服务端上传,不阻断业务
    if (error instanceof UploadError) throw error;
    console.warn("直传初始化失败,回退服务端上传:", error);
  }

  if (init?.mode === "reuse") {
    onProgress?.(100);
    return reuseResult(init);
  }

  if (init?.mode === "direct" && init.upload && init.ticket) {
    try {
      await putDirectObject(init.upload, file, pct =>
        onProgress?.(Math.round(10 + pct * 0.85))
      );
      const res = await post<ApiEnvelope<DirectCompleteResult>>(
        "attachment/direct/complete",
        { ticket: init.ticket },
        { timeout: DIRECT_COMPLETE_TIMEOUT }
      );
      if (!isOk(res)) throw new UploadError(res as unknown as ApiEnvelope);
      onProgress?.(100);
      return { success: true, data: res.data as any } as UploadResult;
    } catch (error) {
      // 直传常见失败是 Bucket 未配置 CORS;清理半成品后回退服务端中转,保证上传可用
      await abortDirect(init.ticket);
      console.warn("预签名直传失败,回退服务端上传:", error);
    }
  }

  // 3. 服务端上传(本地存储/不支持直传的驱动/直传失败兜底)
  const proxyProgress: UploadProgress = pct =>
    onProgress?.(Math.round(10 + pct * 0.9));
  const res =
    file.size > config.chunk_size
      ? await uploadFileInChunks(
          file,
          module || undefined,
          config,
          proxyProgress
        )
      : await uploadSingleFile(file, type, module, proxyProgress);
  onProgress?.(100);
  return res;
};

/**
 * 根据文件ID获取文件信息
 * @param id 文件ID
 */
export const getFileInfo = (id: number | string) => {
  return get<UploadResult>(`attachment/url?id=${id}`);
};
