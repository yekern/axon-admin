<script setup lang="ts">
/**
 * ImportDialog 通用 Excel 批量导入组件(范式见 docs/architecture/import-flow-design.md)。
 * 职责:模板下载引导 + 文件选择 + 上传 + 结果回执展示(成功数/失败行表/错误 CSV 下载)。
 * 不感知列结构——模板与列由后端 template 接口决定,业务页面只传 URL。
 */
import { ref } from "vue";
import { useI18n } from "vue-i18n";
import { ElMessage } from "element-plus";
import { http } from "@/utils/http";
import { errText, errorMessage, isOk } from "@/utils/result";
import { saveBlob } from "@/utils/download";
import { i18n } from "@/locales";
import { Download, UploadFilled } from "@element-plus/icons-vue";

interface Props {
  /** 上传 POST 地址(完整路径,如 /admin/api/dict/item/import) */
  importUrl: string;
  /** 模板下载 GET 地址(完整路径) */
  templateUrl: string;
  /** 下载模板文件名(浏览器下载命名) */
  templateName?: string;
  /** 触发按钮文案 */
  buttonText?: string;
  /** 额外表单字段(如 dict_type),随文件一并提交 */
  extraFields?: Record<string, string>;
  /** 按钮权限码(如 dict:item:import);不传则不做权限控制 */
  auth?: string;
  /** 触发按钮类型(默认 primary,与同组「新增」按钮一致) */
  buttonType?: "primary" | "success" | "warning" | "danger" | "info";
  /** 文件大小上限(MB) */
  maxSize?: number;
}

const { t } = useI18n();

const props = withDefaults(defineProps<Props>(), {
  templateName: "",
  buttonText: "",
  extraFields: () => ({}),
  auth: "",
  buttonType: "primary",
  maxSize: 2
});

const emit = defineEmits<{
  /** 导入流程结束(无论成败),父组件刷新列表 */
  imported: [result: any];
}>();

const visible = ref(false);
const uploading = ref(false);
const selectedFile = ref<File | null>(null);
// 上传结果态:null=未上传;ok=全部成功;partial=部分失败
const resultState = ref<{
  total: number;
  success: number;
  errors: Array<{ row: number; reason: string }>;
} | null>(null);

const open = () => {
  selectedFile.value = null;
  resultState.value = null;
  visible.value = true;
};

// 模板下载必须走 axios(Authorization 头),裸 <a href> 会被 JWTAuth 拦成
// JSON 导致存出损坏文件;blob + Content-Disposition 文件名解析同
// utils/download.ts downloadExport 惯例。
const downloading = ref(false);
const downloadTemplate = async () => {
  if (downloading.value) return;
  downloading.value = true;
  let filename = props.templateName || t("importDialog.templateName");
  try {
    const res: any = await http.request("get", props.templateUrl, undefined, {
      responseType: "blob",
      beforeResponseCallback: resp => {
        const cd: string = resp?.headers?.["content-disposition"] ?? "";
        const match =
          /filename\*=UTF-8''([^;]+)/i.exec(cd) ||
          /filename="?([^";]+)"?/i.exec(cd);
        const raw = match?.[1];
        if (raw) {
          try {
            filename = decodeURIComponent(raw);
          } catch {
            /* 保留默认名 */
          }
        }
      }
    });
    // 业务失败(HTTP 200 + JSON 体,如未登录/超限):解析提示,不落损坏文件
    if (res instanceof Blob && res.type.indexOf("application/json") === 0) {
      const body = JSON.parse(await res.text()) as {
        message?: string;
        data?: unknown;
      };
      ElMessage.error(
        typeof body.data === "string" && body.data
          ? body.data
          : body.message || t("importDialog.downloadFail")
      );
      return;
    }
    if (!(res instanceof Blob) || res.size === 0) {
      ElMessage.error(t("importDialog.downloadFailEmpty"));
      return;
    }
    saveBlob(res, filename);
  } catch (error) {
    ElMessage.error(errorMessage(error, t("importDialog.downloadFail")));
  } finally {
    downloading.value = false;
  }
};

const pickFile = (file: File) => {
  if (!/\.xlsx$/i.test(file.name)) {
    ElMessage.error(t("importDialog.xlsxOnly"));
    return false;
  }
  if (file.size > props.maxSize * 1024 * 1024) {
    ElMessage.error(t("importDialog.fileTooLarge", { maxSize: props.maxSize }));
    return false;
  }
  selectedFile.value = file;
  return false; // 阻止 el-upload 自动上传
};

const doImport = async () => {
  if (!selectedFile.value) {
    ElMessage.warning(t("importDialog.chooseFirst"));
    return;
  }
  uploading.value = true;
  try {
    const formData = new FormData();
    formData.append("file", selectedFile.value);
    Object.entries(props.extraFields).forEach(([k, v]) =>
      formData.append(k, v)
    );
    const res: any = await http.request("post", props.importUrl, {
      data: formData,
      headers: { "Content-Type": "multipart/form-data" }
    });
    if (isOk(res)) {
      const data = res.data || { total: 0, success: 0, errors: [] };
      resultState.value = data;
      if (data.errors && data.errors.length > 0) {
        ElMessage.warning(
          t("importDialog.importedWarn", {
            success: data.success,
            fail: data.errors.length
          })
        );
      } else {
        ElMessage.success(
          t("importDialog.importedSuccess", { success: data.success })
        );
      }
      emit("imported", data);
    } else {
      ElMessage.error(errText(res, i18n.global.t("common.importFail")));
    }
  } catch (error: unknown) {
    // 网络/上传异常不能静默:提示失败,对话框保持打开便于重试
    ElMessage.error(errorMessage(error, i18n.global.t("common.importFail")));
  } finally {
    uploading.value = false;
  }
};

// 错误清单导出 CSV(前端生成,无需后端接口)
const downloadErrorCsv = () => {
  const errors: Array<{ row: number; reason: string }> =
    resultState.value?.errors || [];
  const header = "\uFEFF" + t("importDialog.csvHeader") + "\n"; // BOM 防 Excel 中文乱码
  const body = errors
    .map(e => `${e.row},"${String(e.reason).replace(/"/g, '""')}"`)
    .join("\n");
  const blob = new Blob([header + body], { type: "text/csv;charset=utf-8" });
  saveBlob(blob, t("importDialog.errorCsvFile"));
};
</script>

<template>
  <el-button v-if="auth" v-auth="auth" :type="buttonType" @click="open">{{
    buttonText || $t("importDialog.batchImport")
  }}</el-button>
  <el-button v-else :type="buttonType" @click="open">{{
    buttonText || $t("importDialog.batchImport")
  }}</el-button>

  <el-dialog
    v-model="visible"
    :title="$t('importDialog.batchImport')"
    width="640px"
    :close-on-click-modal="false"
  >
    <template v-if="!resultState">
      <div class="import-step">
        <p class="step-title">{{ $t("importDialog.stepDownload") }}</p>
        <el-link
          class="template-link"
          type="primary"
          underline="never"
          :loading="downloading"
          @click="downloadTemplate"
          ><el-icon><Download /></el-icon
          ><span>{{
            $t("importDialog.templateLinkLabel", {
              name: templateName || $t("importDialog.templateName")
            })
          }}</span></el-link
        >
      </div>
      <div class="import-step">
        <p class="step-title">{{ $t("importDialog.stepPick") }}</p>
        <el-upload
          drag
          accept=".xlsx"
          :auto-upload="false"
          :show-file-list="false"
          :before-upload="pickFile"
          :on-change="(file: any) => pickFile(file.raw)"
          :limit="1"
        >
          <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
          <div class="el-upload__text">
            {{ $t("importDialog.uploadDragText") }}
            <em>{{ $t("importDialog.clickPick") }}</em>
          </div>
          <template #tip>
            <div class="el-upload__tip">
              {{ $t("importDialog.uploadTip", { maxSize }) }}
              <span v-if="selectedFile" class="file-name">
                {{
                  $t("importDialog.pickedPrefix", { name: selectedFile.name })
                }}
              </span>
            </div>
          </template>
        </el-upload>
      </div>
    </template>

    <template v-else>
      <el-result
        icon="success"
        :title="
          $t('importDialog.resultTitle', {
            success: resultState.success,
            total: resultState.total
          })
        "
      >
        <template v-if="resultState.errors.length > 0" #sub-title>
          <el-alert
            type="warning"
            :closable="false"
            :title="$t('importDialog.partialFail')"
          />
        </template>
      </el-result>
      <div v-if="resultState.errors.length > 0" class="error-table">
        <DataTable
          :data="resultState.errors"
          size="small"
          max-height="260"
          :empty-text="$t('importDialog.emptyRows')"
        >
          <el-table-column
            prop="row"
            :label="$t('importDialog.colRow')"
            width="80"
          />
          <el-table-column
            prop="reason"
            :label="$t('importDialog.colReason')"
          />
        </DataTable>
        <div class="error-actions">
          <el-button type="primary" link @click="downloadErrorCsv">{{
            $t("importDialog.downloadErrorCsv")
          }}</el-button>
        </div>
      </div>
    </template>

    <template #footer>
      <el-button @click="visible = false">{{
        $t("importDialog.closeBtn")
      }}</el-button>
      <el-button
        v-if="!resultState"
        type="primary"
        :loading="uploading"
        :disabled="!selectedFile"
        @click="doImport"
        >{{ $t("importDialog.startImport") }}</el-button
      >
    </template>
  </el-dialog>
</template>

<script lang="ts">
// 让自定义组件的 v-auth 指令静默传递(纯声明,无逻辑)
export default {
  name: "ImportDialog",
  inheritAttrs: false
};
</script>

<style scoped>
.import-step {
  margin-bottom: 18px;
}

.step-title {
  margin: 0 0 8px;
  font-size: 14px;
  font-weight: 600;
}

.template-link {
  display: inline-flex;
  gap: 4px;
  align-items: center;
  color: var(--el-color-primary);
  text-decoration: none;
}

.template-link:hover {
  opacity: 0.8;
}

.file-name {
  margin-left: 8px;
  color: var(--el-color-success);
}

.error-table {
  margin-top: -8px;
}

.error-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 8px;
}
</style>
