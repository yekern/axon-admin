import { createSHA256 } from "hash-wasm";

/** 分片读取大小:4MiB —— 大文件哈希的内存占用与进度粒度折中 */
const HASH_CHUNK_SIZE = 4 * 1024 * 1024;

/**
 * 流式计算文件 SHA-256(小写 hex)。
 *
 * 用途:上传前把内容摘要交给服务端做秒传去重。必须流式读取:
 * `crypto.subtle.digest` 需要整文件进内存,512MiB 上限下不可接受。
 * hash-wasm 的 SHA-256 是增量实现,每片只保留 4MiB。
 */
export const sha256File = async (
  file: File,
  onProgress?: (percent: number) => void
): Promise<string> => {
  const hasher = await createSHA256();
  hasher.init();
  const total = file.size || 1;
  for (let offset = 0; offset < file.size; offset += HASH_CHUNK_SIZE) {
    const end = Math.min(offset + HASH_CHUNK_SIZE, file.size);
    const buf = new Uint8Array(await file.slice(offset, end).arrayBuffer());
    hasher.update(buf);
    onProgress?.(Math.min(100, Math.round((end / total) * 100)));
  }
  return hasher.digest("hex");
};
