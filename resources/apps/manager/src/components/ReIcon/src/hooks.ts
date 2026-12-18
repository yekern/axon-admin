import type { iconType } from "./types";
import { h, defineComponent, type Component } from "vue";
import { FontIcon, IconifyIconOnline, IconifyIconOffline } from "../index";
import * as ElementPlusIconsVue from "@element-plus/icons-vue";

/**
 * `ep:xxx` → 本地 Element Plus 图标组件(`@element-plus/icons-vue`)。
 * 菜单等场景的 ep: 图标此前走 IconifyIconOnline 外网请求,内网部署/离线时
 * 图标空白;EP 图标本就以 npm 包本地存在,直接映射组件零网络依赖。
 * 名称映射:`ep:set-up` → SetUp(中划线分词 PascalCase);包内不存在该名则
 * 返回 null 由调用方回退(保持原在线渲染兜底)。
 */
function renderEpIcon(icon: string, attrs?: iconType): Component | null {
  const name = icon
    .slice(3) // 去掉 "ep:"
    .split("-")
    .map(part => part.charAt(0).toUpperCase() + part.slice(1))
    .join("");
  const comp = (ElementPlusIconsVue as Record<string, Component>)[name];
  if (!comp) return null;
  return attrs ? () => h(comp, { ...attrs }) : comp;
}

/**
 * 支持 `iconfont`、自定义 `svg` 以及 `iconify` 中所有的图标
 * @see 点击查看文档图标篇 {@link https://pure-admin.cn/pages/icon/}
 * @param icon 必传 图标
 * @param attrs 可选 iconType 属性
 * @returns Component
 */
export function useRenderIcon(icon: any, attrs?: iconType): Component {
  // iconfont
  const ifReg = /^IF-/;
  // typeof icon === "function" 属于SVG
  if (ifReg.test(icon)) {
    // iconfont
    const name = icon.split(ifReg)[1];
    const iconName = name.slice(
      0,
      name.indexOf(" ") == -1 ? name.length : name.indexOf(" ")
    );
    const iconType = name.slice(name.indexOf(" ") + 1, name.length);
    return defineComponent({
      name: "FontIcon",
      render() {
        return h(FontIcon, {
          icon: iconName,
          iconType,
          ...attrs
        });
      }
    });
  } else if (typeof icon === "string" && icon.startsWith("ep:")) {
    // Element Plus 本地图标优先(离线可用,不依赖 iconify CDN);包内无此名回退在线渲染
    const epIcon = renderEpIcon(icon, attrs);
    if (epIcon) return epIcon;
    return defineComponent({
      name: "Icon",
      render() {
        return h(IconifyIconOnline, {
          icon,
          ...attrs
        });
      }
    });
  } else if (typeof icon === "function" || typeof icon?.render === "function") {
    // svg
    return attrs ? h(icon, { ...attrs }) : icon;
  } else if (typeof icon === "object") {
    return defineComponent({
      name: "OfflineIcon",
      render() {
        return h(IconifyIconOffline, {
          icon: icon,
          ...attrs
        });
      }
    });
  } else {
    // 通过是否存在 : 符号来判断是在线还是本地图标，存在即是在线图标，反之
    return defineComponent({
      name: "Icon",
      render() {
        if (!icon) return;
        const IconifyIcon = icon.includes(":")
          ? IconifyIconOnline
          : IconifyIconOffline;
        return h(IconifyIcon, {
          icon,
          ...attrs
        });
      }
    });
  }
}
