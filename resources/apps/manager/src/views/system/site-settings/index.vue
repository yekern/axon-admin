<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage } from "element-plus";
import { ReAssetPicker } from "@/components/ReAssetPicker";
import { brandInfo, brandSave, type BrandVO } from "@/api/brand";
import {
  securitySettingsInfo,
  securitySettingsSave,
  storageSettingsInfo,
  storageSettingsSave,
  type SecuritySettings,
  type StorageSettings
} from "@/api/site";
import { useAppStoreHook } from "@/store/modules/app";
import { THEME_PACKS } from "@/layout/hooks/useThemePack";
import { hasAuth } from "@/router/utils";
import { errText, errorMessage, isOk } from "@/utils/result";
import { useI18n } from "vue-i18n";

defineOptions({ name: "SiteSettingsPage" });

const { t } = useI18n();
const appStore = useAppStoreHook();

/** 桌面两栏（左分区导航 + 右内容）；窄屏回到顶部横向 Tab */
const tabPosition = computed(() =>
  appStore.getViewportWidth <= 900 ? "top" : "left"
);

/** 当前 Tab:基础设置(品牌) / 安全设置(登录策略) / 存储设置(全局上传策略) */
const activeTab = ref<"basic" | "security" | "storage">("basic");

/** 加载中/保存中 */
const loading = ref(false);
const saving = ref(false);
const loadedAt = ref("");

/** 表单值(与后端 brand.* 七键一一对应;空=使用服务端默认) */
const form = reactive({
  name: "",
  login_subtitle: "",
  footer: "",
  /** 站点 Logo 素材附件 ID(空=内置默认) */
  logo: "",
  /** 品牌主色(空=跟随主题包) */
  primary_color: "",
  /** 品牌默认圆角(0-16;用户偏好优先) */
  radius: 8,
  /** 品牌默认主题包(用户偏好优先) */
  theme_pack: "graphite"
});

const BRAND_HEX = /^#(?:[0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/;

/** 当前生效的展示信息(预览用,来自公开只读接口) */
const preview = reactive<BrandVO>({
  name: "",
  login_subtitle: "",
  footer: "",
  logo_url: "",
  logo_id: "",
  primary_color: "",
  radius: 8,
  theme_pack: "graphite"
});

const load = async (silent = false) => {
  if (!silent) loading.value = true;
  try {
    const res: any = await brandInfo();
    if (!isOk(res) || !res.data) {
      if (!silent) ElMessage.error(errText(res, t("system.siteLoadFail")));
      return;
    }
    const vo = res.data as BrandVO;
    // 表单初始值:显示当前存储值(空=将回退服务端默认,注释明确)
    form.name = vo.name ?? "";
    form.login_subtitle = vo.login_subtitle ?? "";
    form.footer = vo.footer ?? "";
    form.logo = vo.logo_id ?? "";
    form.primary_color = vo.primary_color ?? "";
    form.radius = Number.isFinite(vo.radius) ? vo.radius : 8;
    form.theme_pack = vo.theme_pack || "graphite";
    // 预览区:展示"空=默认"的最终效果
    preview.name = vo.name || t("system.siteDefaultName");
    preview.login_subtitle =
      vo.login_subtitle || t("system.siteDefaultSubtitle");
    preview.footer = vo.footer || t("system.siteDefaultFooter");
    preview.logo_url = vo.logo_url || "";
    preview.logo_id = vo.logo_id || "";
    preview.primary_color = vo.primary_color || "";
    preview.radius = Number.isFinite(vo.radius) ? vo.radius : 8;
    preview.theme_pack = vo.theme_pack || "graphite";
    loadedAt.value = new Date().toLocaleTimeString("zh-CN", { hour12: false });
  } catch (error) {
    if (!silent) ElMessage.error(errorMessage(error, t("system.siteLoadFail")));
  } finally {
    loading.value = false;
  }
};

const handleSave = async () => {
  const primary = form.primary_color.trim();
  if (primary && !BRAND_HEX.test(primary)) {
    ElMessage.error(t("system.sitePrimaryColorInvalid"));
    return;
  }
  saving.value = true;
  try {
    const res: any = await brandSave({
      name: form.name.trim(),
      login_subtitle: form.login_subtitle.trim(),
      footer: form.footer.trim(),
      // ReAssetPicker 移除时回填 undefined(非空串),统一归 "" 再提交
      logo: (form.logo ?? "").trim(),
      primary_color: form.primary_color.trim().toLowerCase(),
      radius: form.radius,
      theme_pack: form.theme_pack
    });
    if (isOk(res)) {
      ElMessage.success(t("system.siteSaveOk"));
      await load(true);
      return;
    }
    ElMessage.error(errText(res, t("system.siteSaveFail")));
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.siteSaveFail")));
  } finally {
    saving.value = false;
  }
};

const handleReset = () => load();

// ==================== 安全设置(存 sys_config,保存即生效) ====================

/** 当前账号是否可保存安全设置(无权限=只读查看,按钮隐藏) */
const canSaveSecurity = computed(() => hasAuth("site:security:save"));

const securityLoading = ref(false);
const securitySaving = ref(false);
const securityLoaded = ref(false);
const securityLoadedAt = ref("");

const securityForm = reactive<SecuritySettings>({
  captcha_enabled: true,
  totp_enabled: true,
  require_2fa: false,
  risk_enabled: true,
  risk_captcha_score: 45,
  risk_geo_enabled: true,
  risk_ip_window_minutes: 60,
  single_session: false,
  password_min_length: 8,
  password_require_complexity: true
});

const loadSecurity = async () => {
  securityLoading.value = true;
  try {
    const res: any = await securitySettingsInfo();
    if (!isOk(res) || !res.data) {
      ElMessage.error(errText(res, t("system.siteSecLoadFail")));
      return;
    }
    Object.assign(securityForm, res.data as SecuritySettings);
    securityLoaded.value = true;
    securityLoadedAt.value = new Date().toLocaleTimeString("zh-CN", {
      hour12: false
    });
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.siteSecLoadFail")));
  } finally {
    securityLoading.value = false;
  }
};

const handleTabChange = (name: string | number) => {
  if (name === "security" && !securityLoaded.value) loadSecurity();
  if (name === "storage" && !storageLoaded.value) loadStorage();
};

const handleSecuritySave = async () => {
  if (!securityLoaded.value) return;
  securitySaving.value = true;
  try {
    const res: any = await securitySettingsSave({ ...securityForm });
    if (isOk(res)) {
      ElMessage.success(t("system.siteSecSaveOk"));
      await loadSecurity();
      return;
    }
    ElMessage.error(errText(res, t("system.siteSecSaveFail")));
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.siteSecSaveFail")));
  } finally {
    securitySaving.value = false;
  }
};

// ==================== 存储设置(全局上传/图片策略,存 sys_config) ====================

const BYTES_PER_MB = 1048576;
const mbToBytes = (mb: number): number => Math.round((mb || 0) * BYTES_PER_MB);
const bytesToMb = (bytes: number): number =>
  Math.round((bytes || 0) / BYTES_PER_MB);

/** 当前账号是否可保存存储设置 */
const canSaveStorage = computed(() => hasAuth("site:storage:save"));

const storageLoading = ref(false);
const storageSaving = ref(false);
const storageLoaded = ref(false);
const storageLoadedAt = ref("");

/** 表单值:字节字段按 MB 输入/展示;0=使用服务端默认 */
const storageForm = reactive({
  allowed_types: [] as string[],
  max_upload_mb: 0,
  chunk_mb: 0,
  rate_per_minute: 120,
  daily_quota_mb: 0,
  image_enabled: true,
  image_thumb_max_side: 320,
  image_quality_level: "medium" as "high" | "medium" | "low",
  image_processor: "auto" as "auto" | "native" | "imgproxy" | "local",
  image_service_url: "",
  image_service_key: "",
  image_service_salt: ""
});

const loadStorage = async () => {
  storageLoading.value = true;
  try {
    const res: any = await storageSettingsInfo();
    if (!isOk(res) || !res.data) {
      ElMessage.error(errText(res, t("system.siteStorageLoadFail")));
      return;
    }
    const vo = res.data as StorageSettings;
    storageForm.allowed_types = [...(vo.allowed_types ?? [])];
    storageForm.max_upload_mb = bytesToMb(vo.max_upload_size);
    storageForm.chunk_mb = bytesToMb(vo.chunk_size);
    storageForm.rate_per_minute = vo.rate_per_minute;
    storageForm.daily_quota_mb = bytesToMb(vo.daily_quota);
    storageForm.image_enabled = vo.image_enabled;
    storageForm.image_thumb_max_side = vo.image_thumb_max_side;
    storageForm.image_quality_level = vo.image_quality_level || "medium";
    storageForm.image_processor = vo.image_processor || "auto";
    storageForm.image_service_url = vo.image_service_url || "";
    storageForm.image_service_key = vo.image_service_key || "";
    storageForm.image_service_salt = vo.image_service_salt || "";
    storageLoaded.value = true;
    storageLoadedAt.value = new Date().toLocaleTimeString("zh-CN", {
      hour12: false
    });
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.siteStorageLoadFail")));
  } finally {
    storageLoading.value = false;
  }
};

/** 扩展名输入框:回车/失焦/点「添加」时按逗号、分号、空白拆分并去重 */
const typeInput = ref("");
const addTypes = () => {
  const raw = typeInput.value.trim();
  if (!raw) return;
  for (const part of raw.split(/[,，;；\s]+/)) {
    let value = part.trim().toLowerCase();
    if (!value) continue;
    if (value.startsWith("*")) {
      value =
        "*" +
        (value.slice(1).startsWith(".")
          ? value.slice(1)
          : `.${value.slice(1)}`);
    } else if (!value.startsWith(".")) {
      value = `.${value}`;
    }
    if (!storageForm.allowed_types.includes(value)) {
      storageForm.allowed_types.push(value);
    }
  }
  typeInput.value = "";
};
const removeType = (value: string) => {
  storageForm.allowed_types = storageForm.allowed_types.filter(
    item => item !== value
  );
};

const handleStorageSave = async () => {
  if (!storageLoaded.value) return;
  // 输入框里尚未回车的扩展名也算本次修改
  addTypes();
  storageSaving.value = true;
  try {
    const res: any = await storageSettingsSave({
      allowed_types: [...storageForm.allowed_types],
      max_upload_size: mbToBytes(storageForm.max_upload_mb),
      chunk_size: mbToBytes(storageForm.chunk_mb),
      rate_per_minute: storageForm.rate_per_minute,
      daily_quota: mbToBytes(storageForm.daily_quota_mb),
      image_enabled: storageForm.image_enabled,
      image_thumb_max_side: storageForm.image_thumb_max_side,
      image_quality_level: storageForm.image_quality_level,
      image_processor: storageForm.image_processor,
      image_service_url: storageForm.image_service_url.trim(),
      image_service_key: storageForm.image_service_key.trim(),
      image_service_salt: storageForm.image_service_salt.trim()
    });
    if (isOk(res)) {
      ElMessage.success(t("system.siteStorageSaveOk"));
      await loadStorage();
      return;
    }
    ElMessage.error(errText(res, t("system.siteStorageSaveFail")));
  } catch (error) {
    ElMessage.error(errorMessage(error, t("system.siteStorageSaveFail")));
  } finally {
    storageSaving.value = false;
  }
};

onMounted(() => load());
</script>

<template>
  <PageLayout :title="t('system.siteTitle')" :desc="t('system.siteDesc')">
    <el-tabs
      v-model="activeTab"
      :tab-position="tabPosition"
      class="site-tabs"
      @tab-change="handleTabChange"
    >
      <!-- 基础设置:站点品牌 -->
      <el-tab-pane :label="t('system.siteTabBasic')" name="basic">
        <div class="basic-columns">
          <section class="form-panel">
            <div class="panel-tip">
              <span class="tip-dot" />
              {{ t("system.sitePanelTip") }}
            </div>
            <el-form
              v-loading="loading"
              :model="form"
              label-position="top"
              class="brand-form"
            >
              <el-form-item
                :label="t('system.siteNameLabel')"
                class="form-item"
              >
                <el-input
                  v-model="form.name"
                  :placeholder="t('system.siteNamePlaceholder')"
                  maxlength="64"
                  clearable
                />
                <p class="field-hint">{{ t("system.siteNameHint") }}</p>
              </el-form-item>

              <el-form-item
                :label="t('system.siteSubtitleLabel')"
                class="form-item"
              >
                <el-input
                  v-model="form.login_subtitle"
                  :placeholder="t('system.siteSubtitlePlaceholder')"
                  maxlength="256"
                  clearable
                />
                <p class="field-hint">{{ t("system.siteSubtitleHint") }}</p>
              </el-form-item>

              <el-form-item
                :label="t('system.siteFooterLabel')"
                class="form-item"
              >
                <el-input
                  v-model="form.footer"
                  :placeholder="t('system.siteFooterPlaceholder')"
                  maxlength="256"
                  clearable
                />
                <p class="field-hint">{{ t("system.siteFooterHint") }}</p>
              </el-form-item>

              <el-form-item
                :label="t('system.siteLogoLabel')"
                class="form-item"
              >
                <div class="logo-row">
                  <ReAssetPicker
                    v-model="form.logo"
                    type="image"
                    module="brand"
                    class="logo-picker"
                  />
                </div>
                <p class="field-hint">{{ t("system.siteLogoHint") }}</p>
              </el-form-item>

              <div class="section-title">
                {{ t("system.siteThemeSection") }}
              </div>

              <el-form-item
                :label="t('system.siteThemePackLabel')"
                class="form-item"
              >
                <el-select
                  v-model="form.theme_pack"
                  style="width: 100%; max-width: 280px"
                >
                  <el-option
                    v-for="pack in THEME_PACKS"
                    :key="pack.id"
                    :label="t(pack.labelKey)"
                    :value="pack.id"
                  />
                </el-select>
                <p class="field-hint">{{ t("system.siteThemePackHint") }}</p>
              </el-form-item>

              <el-form-item
                :label="t('system.sitePrimaryColorLabel')"
                class="form-item"
              >
                <div class="color-row">
                  <el-color-picker
                    :model-value="form.primary_color"
                    @update:model-value="
                      value => (form.primary_color = value || '')
                    "
                  />
                  <el-input
                    v-model="form.primary_color"
                    class="color-input"
                    placeholder="#RRGGBB"
                    clearable
                  />
                </div>
                <p class="field-hint">
                  {{ t("system.sitePrimaryColorHint") }}
                </p>
              </el-form-item>

              <el-form-item
                :label="t('system.siteRadiusLabel')"
                class="form-item"
              >
                <el-input-number
                  v-model="form.radius"
                  :min="0"
                  :max="16"
                  :step="4"
                  style="width: 160px"
                />
                <p class="field-hint">{{ t("system.siteRadiusHint") }}</p>
              </el-form-item>

              <div class="form-actions axon-sticky-actions">
                <el-button
                  v-auth="'brand:save'"
                  type="primary"
                  :loading="saving"
                  @click="handleSave"
                >
                  {{ t("system.siteSaveBtn") }}
                </el-button>
                <!-- 重置=重新拉取(只读),无需按钮权限 -->
                <el-button :disabled="loading" @click="handleReset">{{
                  t("system.siteReloadBtn")
                }}</el-button>
                <span class="save-tip">
                  {{ t("system.siteLoadTip", { time: loadedAt || "—" }) }}
                </span>
              </div>
            </el-form>
          </section>

          <!-- 生效预览 -->
          <section class="preview-panel">
            <h3 class="preview-title">{{ t("system.sitePreviewTitle") }}</h3>
            <div
              class="preview-box"
              :style="{
                '--preview-primary':
                  form.primary_color || 'var(--el-color-primary)'
              }"
            >
              <div class="preview-brand">
                <img
                  v-if="preview.logo_url"
                  class="preview-logo"
                  :src="preview.logo_url"
                  :alt="preview.name"
                />
                <div v-else class="preview-logo placeholder">LOGO</div>
                <span class="preview-name">{{ preview.name }}</span>
              </div>
              <p class="preview-sub">{{ preview.login_subtitle }}</p>
              <p class="preview-footer">{{ preview.footer }}</p>
              <p class="preview-hint">{{ t("system.sitePreviewHint") }}</p>
            </div>
          </section>
        </div>
      </el-tab-pane>

      <!-- 安全设置:登录验证码/两步验证/风控 -->
      <el-tab-pane :label="t('system.siteTabSecurity')" name="security">
        <section class="form-panel">
          <div class="panel-tip">
            <span class="tip-dot" />
            {{ t("system.siteSecTip") }}
          </div>
          <el-alert
            v-if="securityLoaded && !canSaveSecurity"
            type="info"
            :closable="false"
            show-icon
            class="readonly-alert"
            :title="t('system.siteSecReadonly')"
          />
          <el-form
            v-loading="securityLoading"
            :model="securityForm"
            label-position="top"
            class="brand-form"
          >
            <el-form-item :label="t('system.siteSecCaptcha')" class="form-item">
              <el-switch
                v-model="securityForm.captcha_enabled"
                :disabled="!canSaveSecurity"
              />
              <p class="field-hint">{{ t("system.siteSecCaptchaHint") }}</p>
            </el-form-item>

            <el-form-item :label="t('system.siteSecTotp')" class="form-item">
              <el-switch
                v-model="securityForm.totp_enabled"
                :disabled="!canSaveSecurity"
              />
              <p class="field-hint">{{ t("system.siteSecTotpHint") }}</p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteSecRequire2fa')"
              class="form-item"
            >
              <el-switch
                v-model="securityForm.require_2fa"
                :disabled="!canSaveSecurity || !securityForm.totp_enabled"
              />
              <p class="field-hint">{{ t("system.siteSecRequire2faHint") }}</p>
            </el-form-item>

            <el-form-item :label="t('system.siteSecRisk')" class="form-item">
              <el-switch
                v-model="securityForm.risk_enabled"
                :disabled="!canSaveSecurity"
              />
              <p class="field-hint">{{ t("system.siteSecRiskHint") }}</p>
            </el-form-item>

            <el-form-item
              :label="t('system.siteSecRiskScore')"
              class="form-item"
            >
              <el-input-number
                v-model="securityForm.risk_captcha_score"
                :min="1"
                :max="1000"
                :step="5"
                :disabled="!canSaveSecurity || !securityForm.risk_enabled"
                style="width: 200px"
              />
              <p class="field-hint">{{ t("system.siteSecRiskScoreHint") }}</p>
            </el-form-item>

            <el-form-item :label="t('system.siteSecRiskGeo')" class="form-item">
              <el-switch
                v-model="securityForm.risk_geo_enabled"
                :disabled="!canSaveSecurity || !securityForm.risk_enabled"
              />
              <p class="field-hint">{{ t("system.siteSecRiskGeoHint") }}</p>
            </el-form-item>

            <el-form-item
              :label="t('system.siteSecRiskWindow')"
              class="form-item"
            >
              <el-input-number
                v-model="securityForm.risk_ip_window_minutes"
                :min="1"
                :max="1440"
                :step="10"
                :disabled="!canSaveSecurity || !securityForm.risk_enabled"
                style="width: 200px"
              />
              <p class="field-hint">{{ t("system.siteSecRiskWindowHint") }}</p>
            </el-form-item>

            <el-form-item
              :label="t('system.siteSecSingleSession')"
              class="form-item"
            >
              <el-switch
                v-model="securityForm.single_session"
                :disabled="!canSaveSecurity"
              />
              <p class="field-hint">
                {{ t("system.siteSecSingleSessionHint") }}
              </p>
            </el-form-item>

            <el-form-item
              :label="t('system.siteSecPasswordMinLength')"
              class="form-item"
            >
              <el-input-number
                v-model="securityForm.password_min_length"
                :min="6"
                :max="128"
                :step="1"
                :disabled="!canSaveSecurity"
                style="width: 200px"
              />
              <p class="field-hint">
                {{ t("system.siteSecPasswordMinLengthHint") }}
              </p>
            </el-form-item>

            <el-form-item
              :label="t('system.siteSecPasswordComplexity')"
              class="form-item"
            >
              <el-switch
                v-model="securityForm.password_require_complexity"
                :disabled="!canSaveSecurity"
              />
              <p class="field-hint">
                {{ t("system.siteSecPasswordComplexityHint") }}
              </p>
            </el-form-item>

            <div class="form-actions axon-sticky-actions">
              <el-button
                v-auth="'site:security:save'"
                type="primary"
                :loading="securitySaving"
                :disabled="!canSaveSecurity || !securityLoaded"
                @click="handleSecuritySave"
              >
                {{ t("system.siteSecSaveBtn") }}
              </el-button>
              <el-button :disabled="securityLoading" @click="loadSecurity">{{
                t("system.siteReloadBtn")
              }}</el-button>
              <span class="save-tip">
                {{
                  t("system.siteSecLoadTip", {
                    time: securityLoadedAt || "—"
                  })
                }}
              </span>
            </div>
          </el-form>
        </section>
      </el-tab-pane>

      <!-- 存储设置:全局上传/图片策略 -->
      <el-tab-pane :label="t('system.siteTabStorage')" name="storage">
        <section class="form-panel">
          <div class="panel-tip">
            <span class="tip-dot" />
            {{ t("system.siteStorageTip") }}
          </div>
          <el-alert
            v-if="storageLoaded && !canSaveStorage"
            type="info"
            :closable="false"
            show-icon
            class="readonly-alert"
            :title="t('system.siteStorageReadonly')"
          />
          <el-form
            v-loading="storageLoading"
            :model="storageForm"
            label-position="top"
            class="brand-form"
          >
            <h4 class="section-title">
              {{ t("system.siteStorageUploadSection") }}
            </h4>
            <el-form-item
              :label="t('system.siteStorageAllowedTypes')"
              class="form-item"
            >
              <div class="type-editor">
                <el-tag
                  v-for="item in storageForm.allowed_types"
                  :key="item"
                  :closable="canSaveStorage"
                  :disable-transitions="true"
                  @close="removeType(item)"
                >
                  {{ item }}
                </el-tag>
                <span
                  v-if="!storageForm.allowed_types.length"
                  class="type-empty"
                >
                  {{ t("system.siteStorageNoTypes") }}
                </span>
                <el-input
                  v-model="typeInput"
                  class="type-input"
                  :placeholder="t('system.siteStorageTypePlaceholder')"
                  :disabled="!canSaveStorage"
                  @keyup.enter.prevent="addTypes"
                  @blur="addTypes"
                />
                <el-button :disabled="!canSaveStorage" @click="addTypes">
                  {{ t("system.siteStorageTypeAdd") }}
                </el-button>
              </div>
              <p class="field-hint">
                {{ t("system.siteStorageAllowedTypesHint") }}
              </p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageMaxUpload')"
              class="form-item"
            >
              <el-input-number
                v-model="storageForm.max_upload_mb"
                :min="0"
                :max="2048"
                :step="10"
                :disabled="!canSaveStorage"
                style="width: 200px"
              />
              <p class="field-hint">
                {{ t("system.siteStorageMaxUploadHint") }}
              </p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageChunk')"
              class="form-item"
            >
              <el-input-number
                v-model="storageForm.chunk_mb"
                :min="0"
                :max="2048"
                :step="1"
                :disabled="!canSaveStorage"
                style="width: 200px"
              />
              <p class="field-hint">{{ t("system.siteStorageChunkHint") }}</p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageRate')"
              class="form-item"
            >
              <el-input-number
                v-model="storageForm.rate_per_minute"
                :min="0"
                :max="100000"
                :step="10"
                :disabled="!canSaveStorage"
                style="width: 200px"
              />
              <p class="field-hint">{{ t("system.siteStorageRateHint") }}</p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageDailyQuota')"
              class="form-item"
            >
              <el-input-number
                v-model="storageForm.daily_quota_mb"
                :min="0"
                :step="100"
                :disabled="!canSaveStorage"
                style="width: 200px"
              />
              <p class="field-hint">
                {{ t("system.siteStorageDailyQuotaHint") }}
              </p>
            </el-form-item>

            <h4 class="section-title">
              {{ t("system.siteStorageImageSection") }}
            </h4>
            <el-form-item
              :label="t('system.siteStorageImageEnabled')"
              class="form-item"
            >
              <el-switch
                v-model="storageForm.image_enabled"
                :disabled="!canSaveStorage"
              />
              <p class="field-hint">
                {{ t("system.siteStorageImageEnabledHint") }}
              </p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageThumb')"
              class="form-item"
            >
              <el-input-number
                v-model="storageForm.image_thumb_max_side"
                :min="0"
                :max="8192"
                :step="20"
                :disabled="!canSaveStorage || !storageForm.image_enabled"
                style="width: 200px"
              />
              <p class="field-hint">{{ t("system.siteStorageThumbHint") }}</p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageQualityLevel')"
              class="form-item"
            >
              <el-radio-group
                v-model="storageForm.image_quality_level"
                :disabled="!canSaveStorage || !storageForm.image_enabled"
              >
                <el-radio-button value="high">
                  {{ t("system.siteStorageQualityHigh") }}
                </el-radio-button>
                <el-radio-button value="medium">
                  {{ t("system.siteStorageQualityMedium") }}
                </el-radio-button>
                <el-radio-button value="low">
                  {{ t("system.siteStorageQualityLow") }}
                </el-radio-button>
              </el-radio-group>
              <p class="field-hint">
                {{ t("system.siteStorageQualityLevelHint") }}
              </p>
            </el-form-item>
            <el-form-item
              :label="t('system.siteStorageProcessor')"
              class="form-item"
            >
              <el-select
                v-model="storageForm.image_processor"
                :disabled="!canSaveStorage || !storageForm.image_enabled"
                style="width: 260px"
              >
                <el-option
                  value="auto"
                  :label="t('system.siteStorageProcessorAuto')"
                />
                <el-option
                  value="native"
                  :label="t('system.siteStorageProcessorNative')"
                />
                <el-option
                  value="imgproxy"
                  :label="t('system.siteStorageProcessorImgproxy')"
                />
                <el-option
                  value="local"
                  :label="t('system.siteStorageProcessorLocal')"
                />
              </el-select>
              <p class="field-hint">
                {{ t("system.siteStorageProcessorHint") }}
              </p>
            </el-form-item>
            <template
              v-if="
                storageForm.image_enabled &&
                (storageForm.image_processor === 'imgproxy' ||
                  storageForm.image_processor === 'auto')
              "
            >
              <el-form-item
                :label="t('system.siteStorageServiceUrl')"
                class="form-item"
              >
                <el-input
                  v-model="storageForm.image_service_url"
                  :disabled="!canSaveStorage"
                  placeholder="https://imgproxy.example.com"
                  style="width: 360px"
                />
                <p class="field-hint">
                  {{ t("system.siteStorageServiceUrlHint") }}
                </p>
              </el-form-item>
              <el-form-item
                :label="t('system.siteStorageServiceKey')"
                class="form-item"
              >
                <el-input
                  v-model="storageForm.image_service_key"
                  :disabled="!canSaveStorage"
                  type="password"
                  show-password
                  placeholder="hex(可留空=unsafe)"
                  style="width: 360px"
                />
              </el-form-item>
              <el-form-item
                :label="t('system.siteStorageServiceSalt')"
                class="form-item"
              >
                <el-input
                  v-model="storageForm.image_service_salt"
                  :disabled="!canSaveStorage"
                  type="password"
                  show-password
                  placeholder="hex(可留空=unsafe)"
                  style="width: 360px"
                />
                <p class="field-hint">
                  {{ t("system.siteStorageServiceSignHint") }}
                </p>
              </el-form-item>
            </template>

            <div class="form-actions axon-sticky-actions">
              <el-button
                v-auth="'site:storage:save'"
                type="primary"
                :loading="storageSaving"
                :disabled="!canSaveStorage || !storageLoaded"
                @click="handleStorageSave"
              >
                {{ t("system.siteStorageSaveBtn") }}
              </el-button>
              <el-button :disabled="storageLoading" @click="loadStorage">{{
                t("system.siteReloadBtn")
              }}</el-button>
              <span class="save-tip">
                {{
                  t("system.siteStorageLoadTip", {
                    time: storageLoadedAt || "—"
                  })
                }}
              </span>
            </div>
          </el-form>
        </section>
      </el-tab-pane>
    </el-tabs>
  </PageLayout>
</template>

<style scoped lang="scss">
.site-tabs {
  /* 不能在这里形成 overflow 滚动容器，否则底部保存栏的 sticky 会失效 */
  overflow: visible;

  :deep(.el-tabs__header.is-left) {
    display: block;
    align-self: flex-start;
    width: 220px;
    height: auto !important;
    padding: 8px;
    margin: 0 24px 0 0;
    background: var(--axon-surface-muted);
    border: 1px solid var(--axon-border);
    border-radius: var(--axon-radius-md, 12px);
  }

  :deep(.el-tabs__nav-wrap.is-left) {
    width: 100%;
  }

  :deep(.el-tabs__nav-wrap.is-left::after) {
    display: none;
  }

  :deep(.el-tabs__active-bar.is-left) {
    display: none;
  }

  :deep(.el-tabs__nav.is-left) {
    display: flex;
    flex-direction: column;
    width: 100%;
  }

  :deep(.el-tabs__item.is-left) {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    width: 100%;
    height: 44px;
    padding: 0 14px !important;
    font-size: 14px;
    font-weight: 500;
    color: var(--axon-text-secondary);
    text-align: left;
    border-radius: var(--axon-radius-sm, 8px);
    transition:
      color var(--axon-duration-fast) var(--axon-ease-out),
      background-color var(--axon-duration-fast) var(--axon-ease-out);
  }

  :deep(.el-tabs__item.is-left:hover) {
    color: var(--axon-text);
    background: var(--axon-surface);
  }

  :deep(.el-tabs__item.is-left.is-active) {
    color: var(--el-color-primary);
    background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
    box-shadow: inset 3px 0 0 var(--el-color-primary);
  }

  :deep(.el-tabs__content) {
    overflow: visible;
  }
}

.form-panel {
  max-width: 820px;
  padding: 20px;
  background: var(--axon-surface);
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--axon-elevation-1);
}

.basic-columns {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 280px;
  gap: 20px;
  align-items: start;
}

.basic-columns .form-panel {
  max-width: none;
}

.panel-tip {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 10px 14px;
  margin-bottom: 16px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  background: color-mix(in srgb, var(--el-color-primary) 7%, transparent);
  border-radius: var(--axon-radius-sm, 8px);

  .tip-dot {
    flex-shrink: 0;
    width: 6px;
    height: 6px;
    background: var(--el-color-primary);
    border-radius: 50%;
  }
}

.readonly-alert {
  margin-bottom: 16px;
}

.type-editor {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  width: 100%;

  .type-input {
    width: 260px;
  }

  .type-empty {
    font-size: 12px;
    color: var(--el-text-color-placeholder);
  }
}

.section-title {
  margin: 4px 0 14px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);

  &:not(:first-child) {
    padding-top: 14px;
    margin-top: 6px;
    border-top: 1px dashed var(--el-border-color-lighter);
  }
}

.brand-form {
  .form-item {
    margin-bottom: 18px;

    :deep(.el-form-item__label) {
      font-weight: 600;
    }

    :deep(.el-form-item__content) {
      display: block;
    }
  }

  .field-hint {
    width: 100%;
    margin: 5px 0 0;
    font-size: 12px;
    line-height: 1.5;
    color: var(--el-text-color-secondary);
  }

  .logo-row {
    display: flex;
    gap: 12px;
    align-items: center;

    .logo-picker {
      max-width: 320px;
    }
  }

  .color-row {
    display: flex;
    gap: 10px;
    align-items: center;
  }

  .color-input {
    flex: 1;
    min-width: 0;
  }

  .form-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
    padding: 14px 20px;
    margin: 8px -20px -20px;
    border-top: 1px solid var(--axon-border);

    .save-tip {
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }
  }
}

.preview-panel {
  position: sticky;
  top: 16px;
  max-width: none;
  padding: 16px;
  margin-top: 0;
  background: var(--axon-surface);
  border: 1px solid var(--axon-border);
  border-radius: var(--axon-radius-md, 12px);
  box-shadow: var(--axon-elevation-1);

  .preview-title {
    margin: 0 0 12px;
    font-size: 15px;
    font-weight: 600;
    color: var(--axon-text);
  }

  .preview-box {
    padding: 18px 20px;
    color: var(--axon-on-primary);
    background: linear-gradient(
      120deg,
      color-mix(in srgb, var(--preview-primary) 70%, black) 0%,
      var(--preview-primary) 55%,
      color-mix(in srgb, var(--preview-primary) 55%, black) 130%
    );
    border-radius: var(--axon-radius-md, 12px);

    .preview-brand {
      display: flex;
      gap: 12px;
      align-items: center;

      .preview-logo {
        width: 44px;
        height: 44px;
        object-fit: cover;
        background: rgb(255 255 255 / 90%);
        border-radius: var(--axon-radius-md, 12px);

        &.placeholder {
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 11px;
          font-weight: 700;
          color: var(--el-color-primary);
          letter-spacing: 1px;
        }
      }

      .preview-name {
        font-size: 22px;
        font-weight: 700;
      }
    }

    .preview-sub {
      margin: 14px 0 0;
      font-size: 13px;
      color: color-mix(in srgb, var(--axon-on-primary) 85%, transparent);
    }

    .preview-footer {
      margin: 6px 0 0;
      font-size: 11px;
      color: color-mix(in srgb, var(--axon-on-primary) 62%, transparent);
    }

    .preview-hint {
      margin: 14px 0 0;
      font-size: 11px;
      color: color-mix(in srgb, var(--axon-on-primary) 48%, transparent);
    }
  }
}

@media (width <= 1360px) {
  .basic-columns {
    grid-template-columns: minmax(0, 1fr);
  }

  .preview-panel {
    position: static;
  }
}

@media (width <= 900px) {
  .site-tabs :deep(.el-tabs__header.is-left) {
    width: 180px;
    margin-right: 16px;
  }
}
</style>
