import {
  inject,
  provide,
  reactive,
  ref,
  type InjectionKey,
  type Ref
} from "vue";
import { i18n } from "@/locales";
import { message } from "@/utils/message";
import { useUserStoreHook } from "@/store/modules/user";
import { getCaptcha } from "@/api/user";
import { router } from "@/router";
import { initRouter, getTopMenu } from "@/router/utils";
import { errText, errorMessage, isOk } from "@/utils/result";
import { notifyLastLogin } from "../utils/lastLoginNotice";
import type { LastLoginInfo, UserResult } from "@/api/user";
import type { FormInstance } from "element-plus";

/**
 * 登录流程状态机:密码步 / 渐进式图形验证码 / 两步验证(2FA) / 错误码分发 / 成功跳转。
 * 契约:docs/architecture/login-captcha-design.md §3、docs/architecture/admin-totp-2fa-design.md §4/§8。
 *
 * 状态归属:登录页单实例——FormPanel 调 provideLoginFlow() 创建并向后代注入,
 * 2FA 步骤组件用 useLoginFlowInject() 取同一份;状态随页面卸载自然销毁。
 */

/** 登录流程状态与动作(FormPanel 创建并注入,2FA 步骤 inject 消费) */
export interface LoginFlow {
  disabled: Ref<boolean>;
  loading: Ref<boolean>;
  ruleForm: {
    username: string;
    password: string;
    captchaCode: string;
    twoFACode: string;
    /** 记住此设备（仅豁免异地风控信号；密码/2FA/锁定不跳过） */
    rememberDevice: boolean;
  };
  /** 当前步骤:密码步 / 两步验证 / 强制绑定二次认证 */
  loginStage: Ref<"password" | "twofa" | "twofa-bind">;
  captchaRequired: Ref<boolean>;
  captchaId: Ref<string>;
  captchaImage: Ref<string>;
  captchaLoading: Ref<boolean>;
  /** 连续登录失败计数（本地镜像后端口径）：决定验证码出现时机与登录卡片失败反馈 */
  failCount: Ref<number>;
  twoFAChallenge: Ref<string>;
  twoFAUseRecovery: Ref<boolean>;
  /** 登录内绑定:密钥/otpauth(第一个子步骤) */
  twoFABindSetup: Ref<{ secret: string; otpauth_url: string } | null>;
  /** 登录内绑定:激活后一次性恢复码(第二个子步骤;非空即展示恢复码) */
  twoFABindCodes: Ref<string[]>;
  twoFABindLoading: Ref<boolean>;
  fetchCaptcha: () => Promise<void>;
  enterChallenge: () => void;
  exitChallenge: () => void;
  refreshCaptcha: () => void;
  enter2FA: (challengeToken: string) => void;
  exit2FA: () => void;
  toggleTwoFAMode: () => void;
  enter2FABind: (challengeToken: string) => void;
  exit2FABind: () => void;
  onLogin: (formEl: FormInstance | undefined) => Promise<void>;
  onLogin2FA: () => void;
  onLogin2FABind: () => void;
}

const loginFlowKey: InjectionKey<LoginFlow> = Symbol("login-flow");

export function useLoginFlow(): LoginFlow {
  const loading = ref(false);
  const disabled = ref(false);
  const ruleForm = reactive({
    username: "",
    password: "",
    captchaCode: "",
    twoFACode: "",
    rememberDevice: false
  });

  // ===== 渐进式图形验证码 =====
  // CAPTCHA_AFTER_FAILURES 为后端 captchaFailures 常量(service.go)的前端镜像:
  // 连续失败满 N 次账号进入持久挑战态,须带验证码直到登录成功一次。
  // 真正强制在后端(captchaGate),此处仅决定 UI 出现时机;后端还会按登录风控
  // (同 IP 换账号/异地/来源未知,见 docs/architecture/login-risk-control-design.md)
  // 提前要码——那种情况本地镜像看不到,由 10009/10010 兜底拉起验证码行,无安全影响。
  const CAPTCHA_AFTER_FAILURES = 3;
  const captchaRequired = ref(false);
  const captchaId = ref("");
  const captchaImage = ref("");
  const captchaLoading = ref(false);
  const failCount = ref(0);

  /** 拉取一张新验证码图(后端开关关闭时返回 captcha_enabled=false → 退出挑战态) */
  async function fetchCaptcha() {
    if (captchaLoading.value) return;
    captchaLoading.value = true;
    try {
      const res: any = await getCaptcha();
      if (!isOk(res)) return;
      const data = res?.data ?? {};
      if (data.captcha_enabled === false) {
        exitChallenge();
        return;
      }
      captchaId.value = data.captcha_id;
      captchaImage.value = data.captcha_image;
    } catch (error) {
      message(
        errorMessage(error, i18n.global.t("framework.login.failed")),
        { type: "error" }
      );
    } finally {
      captchaLoading.value = false;
    }
  }

  /** 进入挑战态:显示验证码输入区并拉新图 */
  function enterChallenge() {
    captchaRequired.value = true;
    ruleForm.captchaCode = "";
    fetchCaptcha();
  }

  /** 退出挑战态(登录成功/锁定/开关关闭):清空 id/图/码 */
  function exitChallenge() {
    captchaRequired.value = false;
    captchaId.value = "";
    captchaImage.value = "";
    ruleForm.captchaCode = "";
  }

  /** 点击图片换一张 */
  function refreshCaptcha() {
    ruleForm.captchaCode = "";
    fetchCaptcha();
  }

  // ===== 两步验证步骤(2FA/TOTP) =====
  // 密码步通过且账号已开启 2FA 时,后端返回 require_2fa + 一次性挑战(不带 token),
  // 登录页切换到动态码输入,提交 POST auth/2fa/login 完成登录。
  const loginStage = ref<"password" | "twofa" | "twofa-bind">("password");
  const twoFAChallenge = ref("");
  const twoFAUseRecovery = ref(false);

  // ===== 强制绑定二次认证(security.require_2fa) =====
  // 密码步通过但账号尚未绑定 2FA:后端返回 require_2fa_bind + 绑定挑战,
  // 前端先扫码绑定、输码激活,激活成功后才拿到会话;恢复码需用户确认后进入控制台。
  const twoFABindSetup = ref<{
    secret: string;
    otpauth_url: string;
  } | null>(null);
  const twoFABindCodes = ref<string[]>([]);
  const twoFABindLoading = ref(false);
  let twoFABindResult: UserResult["data"] | null = null;

  /** 进入两步验证步骤(密码步已通过;界面不回显账号名) */
  function enter2FA(challengeToken: string) {
    exitChallenge();
    loginStage.value = "twofa";
    twoFAChallenge.value = challengeToken;
    twoFAUseRecovery.value = false;
    ruleForm.twoFACode = "";
  }

  /** 退出两步验证步骤(挑战过期/主动返回/登录完成) */
  function exit2FA() {
    loginStage.value = "password";
    twoFAChallenge.value = "";
    twoFAUseRecovery.value = false;
    ruleForm.twoFACode = "";
  }

  /** 动态码 ↔ 恢复码输入切换 */
  function toggleTwoFAMode() {
    twoFAUseRecovery.value = !twoFAUseRecovery.value;
    ruleForm.twoFACode = "";
  }

  /** 进入强制绑定步骤:拉取密钥/otpauth,失败则回密码步 */
  function enter2FABind(challengeToken: string) {
    exitChallenge();
    exit2FA();
    loginStage.value = "twofa-bind";
    twoFAChallenge.value = challengeToken;
    ruleForm.twoFACode = "";
    twoFABindSetup.value = null;
    twoFABindCodes.value = [];
    twoFABindResult = null;
    void loadTwoFABindSetup();
  }

  /** 绑定第一步:用挑战换取密钥与 otpauth URL */
  async function loadTwoFABindSetup() {
    const token = twoFAChallenge.value;
    twoFABindLoading.value = true;
    try {
      const res = await useUserStoreHook().loginBy2FABindSetup(token);
      // 用户在请求期间返回密码步/重新登录:丢弃过期响应。
      if (loginStage.value !== "twofa-bind" || twoFAChallenge.value !== token) {
        return;
      }
      if (isOk(res) && res.data) {
        twoFABindSetup.value = res.data;
        return;
      }
      message(
        errText(res, i18n.global.t("framework.login.twofaBindSetupFailed")),
        { type: "error" }
      );
      exit2FABind();
    } catch {
      message(i18n.global.t("framework.login.twofaBindSetupFailed"), {
        type: "error"
      });
      exit2FABind();
    } finally {
      twoFABindLoading.value = false;
    }
  }

  /** 退出绑定步骤(挑战过期/主动返回/激活失败) */
  function exit2FABind() {
    loginStage.value = "password";
    twoFAChallenge.value = "";
    ruleForm.twoFACode = "";
    twoFABindSetup.value = null;
    twoFABindCodes.value = [];
    twoFABindResult = null;
  }

  /** 恢复码确认后进入控制台(此时会话已签发) */
  function finish2FABind() {
    const result = twoFABindResult;
    if (!result) return;
    twoFABindResult = null;
    void afterLoginSuccess(result.last_login, !!result.must_change_password);
  }

  /** 绑定第二步:动态码激活;成功后展示一次性恢复码,确认后再跳转 */
  function onLogin2FABind() {
    if (loading.value || twoFABindLoading.value) return;
    if (twoFABindCodes.value.length) {
      finish2FABind();
      return;
    }
    const code = ruleForm.twoFACode.trim();
    if (!code) {
      message(i18n.global.t("framework.login.twofaBindCodeRequired"), {
        type: "error"
      });
      return;
    }
    loading.value = true;
    useUserStoreHook()
      .loginBy2FABindActivate({
        challenge_token: twoFAChallenge.value,
        code,
        remember_device: ruleForm.rememberDevice
      })
      .then(res => {
        if (isOk(res)) {
          twoFABindCodes.value = res.data.recovery_codes ?? [];
          twoFABindResult = res.data;
          ruleForm.twoFACode = "";
          return;
        }
        const bizCode = res?.code;
        if (bizCode === 10012) {
          exit2FABind();
        } else if (bizCode === 10013) {
          ruleForm.twoFACode = "";
        } else if (
          bizCode === 10011 ||
          bizCode === 10002 ||
          bizCode === 10003
        ) {
          exit2FABind();
          failCount.value = 0;
        }
        message(errText(res, i18n.global.t("framework.login.failed")), {
          type: "error"
        });
      })
      .catch(error => {
        message(
          errorMessage(error, i18n.global.t("framework.login.failed")),
          { type: "error" }
        );
      })
      .finally(() => (loading.value = false));
  }

  /** 登录完成(密码步直通或两步验证通过)后的统一跳转 */
  function afterLoginSuccess(
    lastLogin?: LastLoginInfo | null,
    mustChangePassword = false
  ) {
    exitChallenge();
    exit2FA();
    exit2FABind();
    failCount.value = 0;
    // 登录提醒:报告上次登录的时间/IP/归属地(快照由后端在覆盖前取好,见 login-notice-design.md)
    notifyLastLogin(lastLogin);
    return initRouter()
      .then(() => {
        disabled.value = true;
        // 初始/重置密码:直接进个人中心改密;服务端只放行自助接口,避免用户到处点都 10003。
        const target = mustChangePassword
          ? "/permission/user/profile"
          : getTopMenu(true).path;
        return router
          .push(target)
          .then(() => {
            message(
              i18n.global.t(
                mustChangePassword
                  ? "framework.login.mustChangePassword"
                  : "framework.login.success"
              ),
              { type: mustChangePassword ? "warning" : "success" }
            );
          })
          .finally(() => (disabled.value = false));
      })
      .catch(error => {
        disabled.value = false;
        message(
          errorMessage(error, i18n.global.t("framework.login.failed")),
          { type: "error" }
        );
      });
  }

  /** 密码步提交(图形码挑战态时携带 captcha_id/captcha_code) */
  const onLogin = async (formEl: FormInstance | undefined) => {
    if (!formEl) return;
    // 两步验证步骤:不走密码表单规则,直接提交动态码/恢复码
    if (loginStage.value === "twofa") {
      onLogin2FA();
      return;
    }
    if (loginStage.value === "twofa-bind") {
      onLogin2FABind();
      return;
    }
    await formEl.validate(valid => {
      if (valid) {
        loading.value = true;
        useUserStoreHook()
          .loginByUsername({
            username: ruleForm.username,
            password: ruleForm.password,
            // 未进入挑战态时传空串,后端未要求会忽略(无副作用)
            captcha_id: captchaRequired.value ? captchaId.value : "",
            captcha_code: captchaRequired.value ? ruleForm.captchaCode : "",
            remember_device: ruleForm.rememberDevice
          })
          .then((res: any) => {
            if (isOk(res)) {
              // 账号已开启两步验证:本次不发会话,切换验证码步骤
              // (挑战一次性 5 分钟,见 docs/architecture/admin-totp-2fa-design.md §4)
              if (res?.data?.require_2fa) {
                enter2FA(res?.data?.challenge_token ?? "");
                return;
              }
              if (res?.data?.require_2fa_bind) {
                enter2FABind(res?.data?.challenge_token ?? "");
                return;
              }
              return afterLoginSuccess(
                res?.data?.last_login,
                !!res?.data?.must_change_password
              );
            } else {
              const code = res?.code;
              if (code === 10009 || code === 10010) {
                // 需验证码 / 码错或过期(旧码已一次性消费,顺带换新图)
                enterChallenge();
              } else if (code === 10011) {
                // 锁定:填码无用,收起验证码区(锁定期满后挑战态仍在,后端会再次要求)
                exitChallenge();
                failCount.value = 0;
              } else if (code === 10002 || code === 10003) {
                // 认证失败:本地镜像后端失败计数,满阈值立即展示验证码(不必等下一次提交)
                failCount.value += 1;
                if (failCount.value >= CAPTCHA_AFTER_FAILURES) enterChallenge();
              }
              message(errText(res, i18n.global.t("framework.login.failed")), {
                type: "error"
              });
            }
          })
          .catch(error => {
            message(
              errorMessage(error, i18n.global.t("framework.login.failed")),
              { type: "error" }
            );
          })
          .finally(() => (loading.value = false));
      }
    });
  };

  /** 两步验证第二步提交:挑战令牌 + 动态码(6 位)或恢复码 */
  function onLogin2FA() {
    if (loading.value) return;
    const code = ruleForm.twoFACode.trim();
    if (!code) {
      message(i18n.global.t("framework.login.twofaCodeRequired"), {
        type: "error"
      });
      return;
    }
    loading.value = true;
    useUserStoreHook()
      .loginBy2FA({
        challenge_token: twoFAChallenge.value,
        code,
        remember_device: ruleForm.rememberDevice
      })
      .then((res: any) => {
        if (isOk(res))
          return afterLoginSuccess(
            res?.data?.last_login,
            !!res?.data?.must_change_password
          );
        const bizCode = res?.code;
        if (bizCode === 10012) {
          // 挑战过期/已作废(账号被强踢等):回密码步重来
          exit2FA();
        } else if (bizCode === 10013) {
          // 码错误(动态码有 30s 窗口,原地重试)
          ruleForm.twoFACode = "";
        } else if (
          bizCode === 10011 ||
          bizCode === 10002 ||
          bizCode === 10003
        ) {
          // 锁定/凭证失效:收起验证步骤,回密码步
          exit2FA();
          failCount.value = 0;
        }
        message(errText(res, i18n.global.t("framework.login.failed")), {
          type: "error"
        });
      })
      .catch(error => {
        message(
          errorMessage(error, i18n.global.t("framework.login.failed")),
          { type: "error" }
        );
      })
      .finally(() => (loading.value = false));
  }

  return {
    // 状态
    loading,
    disabled,
    ruleForm,
    loginStage,
    captchaRequired,
    captchaId,
    captchaImage,
    captchaLoading,
    failCount,
    twoFAChallenge,
    twoFAUseRecovery,
    twoFABindSetup,
    twoFABindCodes,
    twoFABindLoading,
    // 动作
    fetchCaptcha,
    enterChallenge,
    exitChallenge,
    refreshCaptcha,
    enter2FA,
    exit2FA,
    toggleTwoFAMode,
    enter2FABind,
    exit2FABind,
    onLogin,
    onLogin2FA,
    onLogin2FABind
  };
}

/** FormPanel:创建流程状态并注入后代(2FA 步骤) */
export function provideLoginFlow(): LoginFlow {
  const flow = useLoginFlow();
  provide(loginFlowKey, flow);
  return flow;
}

/** 2FA 步骤:取父级注入的流程状态 */
export function useLoginFlowInject(): LoginFlow {
  const flow = inject(loginFlowKey);
  if (!flow) {
    throw new Error("useLoginFlowInject 必须在 <LoginFormPanel> 内使用");
  }
  return flow;
}
