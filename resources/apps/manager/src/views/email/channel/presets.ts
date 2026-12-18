/**
 * 常见邮件服务商 SMTP 预设：只负责填充服务器/端口/加密方式（少数固定账号），
 * 账号、授权码、发件邮箱仍需按提示填写。新增厂商只需在此加一项 + 三语词表。
 */
export interface EmailProviderPreset {
  key: string;
  /** 词表 key（email.presetXxx） */
  labelKey: string;
  /** 授权码/应用密码提示词表 key */
  hintKey: string;
  host: string;
  port: number;
  encryption: "ssl" | "tls" | "none";
  /** 固定账号（如 SendGrid 的 apikey）；不填表示由用户填写 */
  username?: string;
}

export const customPresetKey = "custom";

export const emailProviderPresets: EmailProviderPreset[] = [
  {
    key: "netease163",
    labelKey: "email.presetNetEase163",
    hintKey: "email.presetHintNetEase163",
    host: "smtp.163.com",
    port: 465,
    encryption: "ssl"
  },
  {
    key: "netease126",
    labelKey: "email.presetNetEase126",
    hintKey: "email.presetHintNetEase126",
    host: "smtp.126.com",
    port: 465,
    encryption: "ssl"
  },
  {
    key: "qq",
    labelKey: "email.presetQQ",
    hintKey: "email.presetHintQQ",
    host: "smtp.qq.com",
    port: 465,
    encryption: "ssl"
  },
  {
    key: "tencentExmail",
    labelKey: "email.presetTencentExmail",
    hintKey: "email.presetHintTencentExmail",
    host: "smtp.exmail.qq.com",
    port: 465,
    encryption: "ssl"
  },
  {
    key: "aliyunMail",
    labelKey: "email.presetAliyun",
    hintKey: "email.presetHintAliyun",
    host: "smtp.qiye.aliyun.com",
    port: 465,
    encryption: "ssl"
  },
  {
    key: "gmail",
    labelKey: "email.presetGmail",
    hintKey: "email.presetHintGmail",
    host: "smtp.gmail.com",
    port: 465,
    encryption: "ssl"
  },
  {
    key: "outlook",
    labelKey: "email.presetOutlook",
    hintKey: "email.presetHintOutlook",
    host: "smtp.office365.com",
    port: 587,
    encryption: "tls"
  },
  {
    key: "icloud",
    labelKey: "email.presetICloud",
    hintKey: "email.presetHintICloud",
    host: "smtp.mail.me.com",
    port: 587,
    encryption: "tls"
  },
  {
    key: "sendgrid",
    labelKey: "email.presetSendGrid",
    hintKey: "email.presetHintSendGrid",
    host: "smtp.sendgrid.net",
    port: 587,
    encryption: "tls",
    username: "apikey"
  },
  {
    key: "mailgun",
    labelKey: "email.presetMailgun",
    hintKey: "email.presetHintMailgun",
    host: "smtp.mailgun.org",
    port: 587,
    encryption: "tls"
  }
];

/** 按当前服务器配置反查预设（编辑回显）；无匹配返回 custom */
export function findPresetKey(
  host: string,
  port: number,
  encryption: string
): string {
  const normalized = host.trim().toLowerCase();
  const preset = emailProviderPresets.find(
    item =>
      item.host === normalized &&
      item.port === port &&
      item.encryption === encryption
  );
  return preset?.key ?? customPresetKey;
}
