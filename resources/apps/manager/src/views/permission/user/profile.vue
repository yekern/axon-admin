<script setup lang="ts">
import { ref, onMounted, computed } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import QRCode from "qrcode";
import {
  getUserProfile,
  updateProfile,
  updatePassword,
  get2FAStatus,
  setup2FA,
  activate2FA,
  disable2FA,
  regenerate2FARecoveryCodes,
  getTrustedDevices,
  revokeTrustedDevice,
  type TrustedDeviceItem
} from "@/api/user";
import { ReUpload } from "@/components/ReUpload";
import { useUserStoreHook } from "@/store/modules/user";
import { useRouter } from "vue-router";
import { useI18n } from "vue-i18n";
import { errText, errorMessage, isOk } from "@/utils/result";

defineOptions({
  name: "UserProfile"
});

const { t } = useI18n();

const router = useRouter();
const userStore = useUserStoreHook();

// 当前激活的标签页
const activeTab = ref("profile");

// 用户信息（只读展示）
const userInfo = ref({
  id: null as number | string | null,
  username: "",
  login_at: "",
  login_ip: "",
  roles: [] as string[]
});

// 个人资料表单
const profileForm = ref({
  avatar: null as number | string | null,
  nickname: "",
  email: "",
  mobile: ""
});

// 密码表单
const passwordForm = ref({
  password: "",
  new_password: "",
  new_password_confirm: ""
});

// 表单引用
const profileFormRef = ref();
const passwordFormRef = ref();

// 加载状态
const loading = ref(false);
const passwordLoading = ref(false);

// 个人资料表单验证规则(computed + t,语言切换即时跟随)
const profileRules = computed(() => ({
  nickname: [
    { required: true, message: t("permission.userPlNickname"), trigger: "blur" }
  ],
  email: [
    {
      type: "email" as const,
      message: t("permission.userEmailRule"),
      trigger: "blur"
    }
  ],
  mobile: [
    {
      pattern: /^1[3-9]\d{9}$/,
      message: t("permission.userMobileRule"),
      trigger: "blur"
    }
  ]
}));

// 密码表单验证规则
const passwordRules = computed(() => ({
  password: [
    {
      required: true,
      message: t("permission.userPlCurPassword"),
      trigger: "blur"
    }
  ],
  new_password: [
    {
      required: true,
      message: t("permission.userNewPasswordRule"),
      trigger: "blur"
    },
    {
      min: 6,
      max: 128,
      message: t("permission.userPasswordLenRule"),
      trigger: "blur"
    }
  ],
  new_password_confirm: [
    {
      required: true,
      message: t("permission.userConfirmPasswordRule"),
      trigger: "blur"
    },
    {
      validator: (rule: any, value: string, callback: Function) => {
        if (value !== passwordForm.value.new_password) {
          callback(new Error(t("permission.userPasswordMismatch")));
        } else {
          callback();
        }
      },
      trigger: "blur"
    }
  ]
}));

// 获取用户信息
const fetchUserInfo = async () => {
  try {
    loading.value = true;
    const res: any = await getUserProfile();
    if (isOk(res) && res.data) {
      // 更新用户信息（只读展示）
      userInfo.value = {
        id: res.data.id || null,
        username: res.data.username || "",
        login_at: res.data.login_at || "",
        login_ip: res.data.login_ip || "",
        roles: res.data.roles || []
      };
      // 更新表单数据（可编辑）
      profileForm.value = {
        avatar: res.data.avatar || null,
        nickname: res.data.nickname || "",
        email: res.data.email || "",
        mobile: res.data.mobile || ""
      };
    } else {
      ElMessage.error(errText(res, t("permission.userLoadProfileFail")));
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.userLoadProfileFail")));
  } finally {
    loading.value = false;
  }
};

// 保存个人资料
const handleSaveProfile = async () => {
  if (!profileFormRef.value) return;

  await profileFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      try {
        loading.value = true;
        const res: any = await updateProfile({
          avatar: profileForm.value.avatar,
          nickname: profileForm.value.nickname,
          email: profileForm.value.email,
          mobile: profileForm.value.mobile
        });

        if (isOk(res)) {
          ElMessage.success(t("permission.userSaveProfileOk"));
          // 以服务端为准刷新头像 URL/昵称/角色,并写回 localStorage——只改 store 的话,
          // 刷新页面会从旧 localStorage 初始化,又退回旧头像(需重新登录才更新)。
          await userStore.refreshUserInfo();
          // 重新获取用户信息(头像 ID/昵称等表单回显)
          await fetchUserInfo();
        } else {
          ElMessage.error(errText(res, t("permission.userSaveFail")));
        }
      } catch (error) {
        ElMessage.error(errorMessage(error, t("permission.userSaveFail")));
      } finally {
        loading.value = false;
      }
    }
  });
};

// 修改密码
const handleChangePassword = async () => {
  if (!passwordFormRef.value) return;

  await passwordFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      try {
        passwordLoading.value = true;
        const res: any = await updatePassword({
          password: passwordForm.value.password,
          new_password: passwordForm.value.new_password,
          new_password_confirm: passwordForm.value.new_password_confirm
        });

        if (isOk(res)) {
          ElMessage.success(t("permission.userPasswordOk"));
          // 清空密码表单
          passwordForm.value = {
            password: "",
            new_password: "",
            new_password_confirm: ""
          };
          passwordFormRef.value?.clearValidate();
          // 延迟跳转到登录页
          setTimeout(() => {
            userStore.logOut();
          }, 1500);
        } else {
          ElMessage.error(errText(res, t("permission.userPasswordFail")));
        }
      } catch (error) {
        ElMessage.error(errorMessage(error, t("permission.userPasswordFail")));
      } finally {
        passwordLoading.value = false;
      }
    }
  });
};

// 头像上传成功回调
const handleAvatarChange = (value: number | string | undefined) => {
  profileForm.value.avatar = value || null;
};

// ===== 两步验证(2FA/TOTP;接口见 docs/architecture/admin-totp-2fa-design.md §5) =====
// 个人中心自助绑定:密码确认 → 扫码(密钥手输兜底) → 输码激活 → 恢复码仅展示一次;
// 关闭/重生成恢复码均需密码 + 当前动态码(或恢复码)。
type TwoFADialogKind = "none" | "setup" | "disable" | "regenerate";

const twoFA = ref({
  enabled: false,
  pending: false,
  bound_at: 0,
  recovery_codes_left: 0
});
const trustedDevices = ref<TrustedDeviceItem[]>([]);
const trustedLoading = ref(false);
const trustedRevoking = ref(false);

const twoFADialog = ref<TwoFADialogKind>("none");
const twoFAStep = ref<"password" | "scan" | "codes">("password");
const twoFALoading = ref(false);
const twoFAForm = ref({ password: "", code: "" });
const twoFASecret = ref("");
const twoFAQrCode = ref("");
const twoFARecoveryCodes = ref<string[]>([]);

const twoFADialogVisible = computed({
  get: () => twoFADialog.value !== "none",
  set: (visible: boolean) => {
    if (!visible) twoFADialog.value = "none";
  }
});

const twoFADialogTitle = computed(() => {
  if (twoFAStep.value === "codes") return t("permission.user2faCodesTitle");
  if (twoFADialog.value === "setup") {
    return twoFAStep.value === "scan"
      ? t("permission.user2faScanTitle")
      : t("permission.user2faEnable");
  }
  if (twoFADialog.value === "disable") return t("permission.user2faDisable");
  if (twoFADialog.value === "regenerate") {
    return t("permission.user2faRegenCodes");
  }
  return "";
});

const fetch2FAStatus = async () => {
  try {
    const res: any = await get2FAStatus();
    if (isOk(res) && res.data) twoFA.value = res.data;
  } catch {
    // 状态拉取失败不阻断页面(徽标保持默认未开启)
  }
};

function openTwoFADialog(kind: Exclude<TwoFADialogKind, "none">) {
  twoFAForm.value = { password: "", code: "" };
  twoFASecret.value = "";
  twoFAQrCode.value = "";
  twoFARecoveryCodes.value = [];
  twoFAStep.value = "password";
  twoFADialog.value = kind;
}

/** 对话框统一提交:按当前步骤分派(setup 两步 / 关闭 / 重生成) */
async function submitTwoFADialog() {
  const pwd = twoFAForm.value.password.trim();
  const code = twoFAForm.value.code.trim();
  if (!pwd) {
    ElMessage.warning(t("permission.user2faPasswordRequired"));
    return;
  }
  // 需要验证码的提交点(扫码激活/关闭/重生成)
  const needCode =
    (twoFADialog.value === "setup" && twoFAStep.value === "scan") ||
    twoFADialog.value === "disable" ||
    twoFADialog.value === "regenerate";
  if (needCode && !code) {
    ElMessage.warning(t("permission.user2faCodeRequired"));
    return;
  }

  twoFALoading.value = true;
  try {
    if (twoFADialog.value === "setup" && twoFAStep.value === "password") {
      // 第一步:密码确认 → 生成密钥与 otpauth URL(重复调用覆盖旧密钥)
      const res: any = await setup2FA(pwd);
      if (!isOk(res)) {
        ElMessage.error(errText(res, t("permission.user2faFail")));
        return;
      }
      twoFASecret.value = res.data.secret;
      twoFAQrCode.value = await QRCode.toDataURL(res.data.otpauth_url, {
        width: 220,
        margin: 1
      });
      twoFAStep.value = "scan";
      return;
    }

    if (twoFADialog.value === "setup") {
      // 第二步:输码激活 → 一次性恢复码
      const res: any = await activate2FA(pwd, code);
      if (!isOk(res)) {
        ElMessage.error(errText(res, t("permission.user2faFail")));
        return;
      }
      twoFARecoveryCodes.value = res.data?.recovery_codes ?? [];
      twoFAStep.value = "codes";
      ElMessage.success(t("permission.user2faActivated"));
      await fetch2FAStatus();
      return;
    }

    if (twoFADialog.value === "regenerate") {
      const res: any = await regenerate2FARecoveryCodes(pwd, code);
      if (!isOk(res)) {
        ElMessage.error(errText(res, t("permission.user2faFail")));
        return;
      }
      twoFARecoveryCodes.value = res.data?.recovery_codes ?? [];
      twoFAStep.value = "codes";
      ElMessage.success(t("permission.user2faCodesRegenerated"));
      await fetch2FAStatus();
      return;
    }

    if (twoFADialog.value === "disable") {
      const res: any = await disable2FA(pwd, code);
      if (!isOk(res)) {
        ElMessage.error(errText(res, t("permission.user2faFail")));
        return;
      }
      twoFADialog.value = "none";
      ElMessage.success(t("permission.user2faDisabled"));
      // 关闭即安全降级:后端已吊销全部会话(当前 token 同步失效) → 登出回登录页
      setTimeout(() => userStore.logOut(), 800);
    }
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.user2faFail")));
  } finally {
    twoFALoading.value = false;
  }
}

async function copyRecoveryCodes() {
  try {
    await navigator.clipboard.writeText(twoFARecoveryCodes.value.join("\n"));
    ElMessage.success(t("permission.user2faCopied"));
  } catch {
    ElMessage.warning(t("permission.user2faCopyFail"));
  }
}

/** 开启时间展示(unix 秒 → 本地时间串) */
function formatBoundAt(ts: number) {
  if (!ts) return "--";
  return new Date(ts * 1000).toLocaleString();
}

/** 受信设备列表(「记住此设备」；仅展示，不含令牌) */
async function fetchTrustedDevices() {
  trustedLoading.value = true;
  try {
    const res: any = await getTrustedDevices();
    if (isOk(res)) trustedDevices.value = res.data ?? [];
    else ElMessage.error(errText(res, t("permission.userTrustedLoadFail")));
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.userTrustedLoadFail")));
  } finally {
    trustedLoading.value = false;
  }
}

async function handleRevokeTrustedDevice(row: TrustedDeviceItem) {
  const confirmed = await ElMessageBox.confirm(
    row.current
      ? t("permission.userTrustedRemoveCurrentConfirm")
      : t("permission.userTrustedRemoveConfirm", { label: row.label }),
    t("permission.userTrustedRemove"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  )
    .then(() => true)
    .catch(() => false);
  if (!confirmed) return;
  trustedRevoking.value = true;
  try {
    const res: any = await revokeTrustedDevice({ id: row.id });
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("permission.userTrustedRemoveFail")));
      return;
    }
    ElMessage.success(t("permission.userTrustedRemoved"));
    await fetchTrustedDevices();
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.userTrustedRemoveFail")));
  } finally {
    trustedRevoking.value = false;
  }
}

async function handleRevokeAllTrustedDevices() {
  const confirmed = await ElMessageBox.confirm(
    t("permission.userTrustedRemoveAllConfirm"),
    t("permission.userTrustedRemoveAll"),
    {
      confirmButtonText: t("common.confirm"),
      cancelButtonText: t("common.cancel"),
      type: "warning"
    }
  )
    .then(() => true)
    .catch(() => false);
  if (!confirmed) return;
  trustedRevoking.value = true;
  try {
    const res: any = await revokeTrustedDevice({ all: true });
    if (!isOk(res)) {
      ElMessage.error(errText(res, t("permission.userTrustedRemoveFail")));
      return;
    }
    ElMessage.success(t("permission.userTrustedRemoved"));
    await fetchTrustedDevices();
  } catch (error) {
    ElMessage.error(errorMessage(error, t("permission.userTrustedRemoveFail")));
  } finally {
    trustedRevoking.value = false;
  }
}

onMounted(() => {
  fetchUserInfo();
  fetch2FAStatus();
  fetchTrustedDevices();
});
</script>

<template>
  <el-card shadow="never" class="profile-card">
    <template #header>
      <div class="card-header">
        <span>{{ t("permission.userProfileTitle") }}</span>
      </div>
    </template>

    <el-tabs v-model="activeTab" class="profile-tabs">
      <!-- 个人资料 -->
      <el-tab-pane :label="t('permission.userProfileTab')" name="profile">
        <!-- 用户信息展示区域 -->
        <el-card shadow="never" class="info-card">
          <template #header>
            <span class="info-card-title">{{
              t("permission.userAccountInfo")
            }}</span>
          </template>
          <el-descriptions :column="2" border>
            <el-descriptions-item :label="t('permission.userUserId')">
              {{ userInfo.id || "--" }}
            </el-descriptions-item>
            <el-descriptions-item :label="t('permission.userUsername')">
              {{ userInfo.username || "--" }}
            </el-descriptions-item>
            <el-descriptions-item :label="t('permission.userLoginTime')">
              {{ userInfo.login_at || "--" }}
            </el-descriptions-item>
            <el-descriptions-item :label="t('permission.userLoginIp')">
              {{ userInfo.login_ip || "--" }}
            </el-descriptions-item>
            <el-descriptions-item :label="t('permission.userRole')" :span="2">
              <el-tag
                v-for="(role, index) in userInfo.roles"
                :key="index"
                size="small"
                effect="plain"
                style="margin-right: 8px"
              >
                {{ role }}
              </el-tag>
              <span v-if="userInfo.roles.length === 0">--</span>
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <!-- 编辑表单区域 -->
        <el-card shadow="never" class="edit-card">
          <template #header>
            <span class="edit-card-title">{{
              t("permission.userEditProfile")
            }}</span>
          </template>
          <el-form
            ref="profileFormRef"
            :model="profileForm"
            :rules="profileRules"
            label-width="auto"
            class="profile-form"
          >
            <el-form-item :label="t('permission.userAvatarLabel')">
              <ReUpload
                v-model="profileForm.avatar"
                type="image"
                module="user/avatar"
                :limit="1"
                :max-size="5"
                :show-file-list="false"
                :preview-size="120"
                @update:modelValue="handleAvatarChange"
              />
              <div class="form-tip">{{ t("permission.userAvatarTip") }}</div>
            </el-form-item>

            <el-form-item :label="t('permission.userNickname')" prop="nickname">
              <el-input
                v-model="profileForm.nickname"
                :placeholder="t('permission.userPlNickname')"
                style="width: 400px"
                maxlength="20"
                show-word-limit
              />
            </el-form-item>

            <el-form-item :label="t('permission.userEmail')" prop="email">
              <el-input
                v-model="profileForm.email"
                :placeholder="t('permission.userPlEmail')"
                style="width: 400px"
              />
            </el-form-item>

            <el-form-item :label="t('permission.userMobile')" prop="mobile">
              <el-input
                v-model="profileForm.mobile"
                :placeholder="t('permission.userPlMobile')"
                style="width: 400px"
                maxlength="11"
              />
            </el-form-item>

            <el-form-item>
              <el-button
                v-auth="'profile:update'"
                type="primary"
                :loading="loading"
                @click="handleSaveProfile"
              >
                {{ t("permission.userSaveChange") }}
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>

      <!-- 修改密码 -->
      <el-tab-pane :label="t('permission.userChangePassword')" name="password">
        <el-form
          ref="passwordFormRef"
          :model="passwordForm"
          :rules="passwordRules"
          label-width="auto"
          class="password-form"
        >
          <el-form-item
            :label="t('permission.userCurPassword')"
            prop="password"
          >
            <el-input
              v-model="passwordForm.password"
              type="password"
              :placeholder="t('permission.userPlCurPassword')"
              style="width: 400px"
              show-password
              autocomplete="off"
            />
          </el-form-item>

          <el-form-item
            :label="t('permission.userNewPassword')"
            prop="new_password"
          >
            <el-input
              v-model="passwordForm.new_password"
              type="password"
              :placeholder="t('permission.userPlNewPassword')"
              style="width: 400px"
              show-password
              autocomplete="off"
            />
          </el-form-item>

          <el-form-item
            :label="t('permission.userConfirmNewPassword')"
            prop="new_password_confirm"
          >
            <el-input
              v-model="passwordForm.new_password_confirm"
              type="password"
              :placeholder="t('permission.userPlConfirmNewPassword')"
              style="width: 400px"
              show-password
              autocomplete="off"
            />
          </el-form-item>

          <el-form-item>
            <el-button
              v-auth="'profile:password'"
              type="primary"
              :loading="passwordLoading"
              @click="handleChangePassword"
            >
              {{ t("permission.userChangePassword") }}
            </el-button>
            <el-button @click="passwordFormRef?.resetFields()">{{
              t("common.reset")
            }}</el-button>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 两步验证(2FA/TOTP):自助绑定/关闭/重生成恢复码 -->
      <el-tab-pane :label="t('permission.user2faTab')" name="twofa">
        <el-card shadow="never" class="edit-card">
          <template #header>
            <div class="twofa-card-head">
              <span class="edit-card-title">{{
                t("permission.user2faTitle")
              }}</span>
              <el-tag
                :type="
                  twoFA.enabled ? 'success' : twoFA.pending ? 'warning' : 'info'
                "
                size="small"
                effect="plain"
              >
                {{
                  twoFA.enabled
                    ? t("permission.user2faOn")
                    : twoFA.pending
                      ? t("permission.user2faPending")
                      : t("permission.user2faOff")
                }}
              </el-tag>
            </div>
          </template>

          <p class="form-tip twofa-desc">
            {{ t("permission.user2faDesc") }}
          </p>

          <el-descriptions v-if="twoFA.enabled" :column="2" border>
            <el-descriptions-item :label="t('permission.user2faBoundAt')">
              {{ formatBoundAt(twoFA.bound_at) }}
            </el-descriptions-item>
            <el-descriptions-item :label="t('permission.user2faCodesLeft')">
              {{ twoFA.recovery_codes_left }}
            </el-descriptions-item>
          </el-descriptions>

          <div class="twofa-btn-row">
            <el-button
              v-if="!twoFA.enabled"
              v-auth="'profile:2fa'"
              type="primary"
              @click="openTwoFADialog('setup')"
            >
              {{
                twoFA.pending
                  ? t("permission.user2faContinue")
                  : t("permission.user2faEnable")
              }}
            </el-button>
            <template v-else>
              <el-button
                v-auth="'profile:2fa'"
                @click="openTwoFADialog('regenerate')"
              >
                {{ t("permission.user2faRegenCodes") }}
              </el-button>
              <el-button
                v-auth="'profile:2fa'"
                type="danger"
                plain
                @click="openTwoFADialog('disable')"
              >
                {{ t("permission.user2faDisable") }}
              </el-button>
            </template>
          </div>
        </el-card>
      </el-tab-pane>

      <!-- 受信设备(记住此设备):按账号列出，可单独/全部移除 -->
      <el-tab-pane :label="t('permission.userTrustedTab')" name="trusted">
        <el-card shadow="never" class="edit-card">
          <template #header>
            <div class="twofa-card-head">
              <span class="edit-card-title">{{
                t("permission.userTrustedTitle")
              }}</span>
              <el-button
                size="small"
                :loading="trustedRevoking"
                :disabled="trustedDevices.length === 0"
                @click="handleRevokeAllTrustedDevices"
              >
                {{ t("permission.userTrustedRemoveAll") }}
              </el-button>
            </div>
          </template>
          <p class="form-tip twofa-desc">
            {{ t("permission.userTrustedDesc") }}
          </p>
          <el-table
            v-loading="trustedLoading"
            :data="trustedDevices"
            size="small"
            border
          >
            <el-table-column
              :label="t('permission.userTrustedLabel')"
              min-width="220"
            >
              <template #default="{ row }">
                <span>{{ row.label }}</span>
                <el-tag
                  v-if="row.current"
                  size="small"
                  type="success"
                  effect="plain"
                  style="margin-left: 8px"
                >
                  {{ t("permission.userTrustedCurrent") }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userTrustedLastIP')"
              width="150"
            >
              <template #default="{ row }">{{ row.last_ip }}</template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userTrustedLastSeen')"
              width="180"
            >
              <template #default="{ row }">
                {{ formatBoundAt(row.last_seen_at) }}
              </template>
            </el-table-column>
            <el-table-column
              :label="t('permission.userTrustedExpires')"
              width="180"
            >
              <template #default="{ row }">
                {{ formatBoundAt(row.expires_at) }}
              </template>
            </el-table-column>
            <el-table-column :label="t('common.action')" width="110">
              <template #default="{ row }">
                <el-button
                  size="small"
                  type="danger"
                  plain
                  :loading="trustedRevoking"
                  @click="handleRevokeTrustedDevice(row as TrustedDeviceItem)"
                >
                  {{ t("permission.userTrustedRemove") }}
                </el-button>
              </template>
            </el-table-column>
            <template #empty>
              <span>{{ t("permission.userTrustedEmpty") }}</span>
            </template>
          </el-table>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 两步验证对话框:密码确认 → 扫码激活 → 恢复码展示(仅一次) -->
    <el-dialog
      v-model="twoFADialogVisible"
      :title="twoFADialogTitle"
      width="520px"
      :close-on-click-modal="false"
      append-to-body
    >
      <div v-if="twoFAStep === 'codes'" class="twofa-codes">
        <el-alert
          type="warning"
          :closable="false"
          show-icon
          :title="t('permission.user2faCodesTip')"
        />
        <ul class="twofa-code-list">
          <li v-for="code in twoFARecoveryCodes" :key="code">{{ code }}</li>
        </ul>
        <el-button size="small" @click="copyRecoveryCodes">
          {{ t("permission.user2faCopy") }}
        </el-button>
      </div>

      <template v-else>
        <div v-if="twoFAStep === 'scan'" class="twofa-scan">
          <img class="twofa-qr" :src="twoFAQrCode" alt="otpauth" />
          <p class="form-tip twofa-secret-tip">
            {{ t("permission.user2faScanTip") }}
            <code>{{ twoFASecret }}</code>
          </p>
        </div>
        <el-form label-width="auto" @submit.prevent>
          <el-form-item :label="t('permission.user2faPassword')">
            <el-input
              v-model="twoFAForm.password"
              type="password"
              show-password
              autocomplete="off"
              :placeholder="t('permission.user2faPlPassword')"
            />
          </el-form-item>
          <el-form-item
            v-if="twoFAStep === 'scan' || twoFADialog !== 'setup'"
            :label="t('permission.user2faCode')"
          >
            <el-input
              v-model="twoFAForm.code"
              :placeholder="t('permission.user2faPlCode')"
              maxlength="11"
              autocomplete="off"
            />
          </el-form-item>
        </el-form>
      </template>

      <template #footer>
        <template v-if="twoFAStep === 'codes'">
          <el-button type="primary" @click="twoFADialogVisible = false">
            {{ t("common.confirm") }}
          </el-button>
        </template>
        <template v-else>
          <el-button @click="twoFADialogVisible = false">
            {{ t("common.cancel") }}
          </el-button>
          <el-button
            type="primary"
            :loading="twoFALoading"
            @click="submitTwoFADialog"
          >
            {{ t("common.confirm") }}
          </el-button>
        </template>
      </template>
    </el-dialog>
  </el-card>
</template>

<style lang="scss" scoped>
.profile-card {
  :deep(.el-card__body) {
    padding: 20px;
  }
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 16px;
  font-weight: 500;
}

.profile-tabs {
  :deep(.el-tabs__header) {
    margin-bottom: 30px;
  }
}

.profile-form,
.password-form {
  max-width: 600px;
  padding: 20px 0;
}

.form-tip {
  margin-top: 8px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.info-card,
.edit-card {
  margin-bottom: 20px;

  :deep(.el-card__body) {
    padding: 20px;
  }
}

.info-card-title,
.edit-card-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-primary);
}

/* ===== 两步验证 tab ===== */
.twofa-card-head {
  display: flex;
  gap: 10px;
  align-items: center;
  justify-content: space-between;
}

.twofa-desc {
  max-width: 640px;
}

.twofa-btn-row {
  margin-top: 16px;
}

.twofa-scan {
  display: flex;
  gap: 18px;
  align-items: center;
  margin-bottom: 8px;
}

.twofa-qr {
  display: block;
  width: 160px;
  height: 160px;
  padding: 6px;

  /* 二维码需要固定白底,不随暗色主题反转 */
  background: white;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: var(--axon-radius-sm, 8px);
}

.twofa-secret-tip {
  min-width: 0;

  code {
    display: inline-block;
    padding: 2px 6px;
    margin-top: 4px;
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    word-break: break-all;
    background: var(--el-fill-color-light);
    border-radius: var(--axon-radius-xs, 6px);
  }
}

.twofa-codes {
  display: flex;
  flex-direction: column;
  gap: 12px;
  align-items: flex-start;
}

.twofa-code-list {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 8px 24px;
  padding: 12px 16px;
  margin: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 13px;
  list-style: none;
  background: var(--el-fill-color-light);
  border-radius: var(--axon-radius-sm, 8px);
}
</style>
