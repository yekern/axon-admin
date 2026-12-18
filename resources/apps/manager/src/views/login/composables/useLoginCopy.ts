import { computed } from "vue";
import { useI18n } from "vue-i18n";

/**
 * 登录页文案(语言切换即时跟随;品牌区/表单区/2FA 步骤共用同一份)。
 * 表单副标题与页脚来自后台 brand.* 配置(见 @/config/brand 的 brandState)。
 */
export function useLoginCopy() {
  const { t } = useI18n();

  const loginPageConfig = computed(() => ({
    // 左侧品牌区
    brand: {
      /** 「控制台」标签：说明这块界面是什么 */
      tag: t("framework.login.consoleTag"),
      /** 主张：断点写在各语文案里（\n，配合 white-space: pre-line） */
      hero: t("framework.login.hero"),
      desc: t("framework.login.brandDesc"),
      features: [
        { text: t("framework.login.feature1") },
        { text: t("framework.login.feature2") },
        { text: t("framework.login.feature3") }
      ]
    },
    // 右侧表单
    form: {
      title: t("framework.login.title"),
      usernamePlaceholder: t("framework.login.usernamePlaceholder"),
      usernameRuleMessage: t("framework.login.usernameRequired"),
      passwordPlaceholder: t("framework.login.passwordPlaceholder"),
      captchaPlaceholder: t("framework.login.captchaPlaceholder"),
      captchaRequiredMsg: t("framework.login.captchaRequiredMsg"),
      captchaRefreshTip: t("framework.login.captchaRefreshTip"),
      note: t("framework.login.note"),
      loginBtn: t("framework.login.loginBtn"),
      loginBtnLoading: t("framework.login.loginBtnLoading"),
      rememberDevice: t("framework.login.rememberDevice"),
      demoTitle: t("framework.login.demoTitle"),
      demoUsername: t("framework.login.demoUsername"),
      demoPassword: t("framework.login.demoPassword"),
      demoFill: t("framework.login.demoFill"),
      // 两步验证步骤(2FA/TOTP;见 docs/architecture/admin-totp-2fa-design.md §8)
      stepCredentials: t("framework.login.stepCredentials"),
      twofaKicker: t("framework.login.twofaKicker"),
      twofaTip: t("framework.login.twofaTip"),
      twofaCodePlaceholder: t("framework.login.twofaCodePlaceholder"),
      twofaRecoveryPlaceholder: t("framework.login.twofaRecoveryPlaceholder"),
      twofaRecoveryTip: t("framework.login.twofaRecoveryTip"),
      twofaUseRecovery: t("framework.login.twofaUseRecovery"),
      twofaUseTotp: t("framework.login.twofaUseTotp"),
      twofaSubmit: t("framework.login.twofaSubmit"),
      twofaBack: t("framework.login.twofaBack"),
      twofaCodeRequired: t("framework.login.twofaCodeRequired"),
      // 强制绑定二次认证(security.require_2fa)
      twofaBindKicker: t("framework.login.twofaBindKicker"),
      twofaBindTip: t("framework.login.twofaBindTip"),
      twofaBindScanTip: t("framework.login.twofaBindScanTip"),
      twofaBindCodePlaceholder: t("framework.login.twofaBindCodePlaceholder"),
      twofaBindSubmit: t("framework.login.twofaBindSubmit"),
      twofaBindCodesTip: t("framework.login.twofaBindCodesTip"),
      twofaBindCopy: t("framework.login.twofaBindCopy"),
      twofaBindCopied: t("framework.login.twofaBindCopied"),
      twofaBindCopyFail: t("framework.login.twofaBindCopyFail"),
      twofaBindContinue: t("framework.login.twofaBindContinue"),
      twofaBindSetupFailed: t("framework.login.twofaBindSetupFailed"),
      twofaBindCodeRequired: t("framework.login.twofaBindCodeRequired"),
      twofaBindBack: t("framework.login.twofaBindBack")
    }
  }));

  return { loginPageConfig };
}
