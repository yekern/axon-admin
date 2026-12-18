import { reactive } from "vue";
import type { FormRules } from "element-plus";
import { i18n } from "@/locales";

/** 登录校验：仅必填。
 *  刻意不做密码格式/强度校验——历史密码可能来自旧策略（改密时的强度规则在
 *  profile 表单里），登录页拦截格式只会把合法用户挡在门外。
 *  （安全审查：此处曾有「临时测试：任意密码都能通过」注释块与旧正则残留，已清理。） */
const loginRules = reactive<FormRules>({
  password: [
    {
      validator: (rule, value, callback) => {
        if (value === "") {
          callback(
            new Error(i18n.global.t("framework.login.passwordRequired"))
          );
        } else {
          callback();
        }
      },
      trigger: "blur"
    }
  ]
});

export { loginRules };
