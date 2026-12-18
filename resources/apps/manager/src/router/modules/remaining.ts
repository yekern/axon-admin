const Layout = () => import("@/layout/index.vue");

export default [
  {
    path: "/login",
    name: "Login",
    component: () => import("@/views/login/index.vue"),
    meta: {
      title: "登录",
      titleKey: "framework.loginLabel",
      showLink: false
    }
  },
  // 全屏403（无权访问）页面
  {
    path: "/access-denied",
    name: "AccessDenied",
    component: () => import("@/views/error/403.vue"),
    meta: {
      title: "403",
      showLink: false
    }
  },
  // 全屏500（服务器出错）页面
  {
    path: "/server-error",
    name: "ServerError",
    component: () => import("@/views/error/500.vue"),
    meta: {
      title: "500",
      showLink: false
    }
  },
  {
    path: "/redirect",
    component: Layout,
    meta: {
      title: "加载中...",
      titleKey: "framework.loading",
      showLink: false
    },
    children: [
      {
        path: "/redirect/:path(.*)",
        name: "Redirect",
        component: () => import("@/layout/redirect.vue")
      }
    ]
  },
  {
    path: "/permission/user/profile",
    component: Layout,
    meta: {
      title: "个人中心",
      titleKey: "framework.profileCenter",
      showLink: false
    },
    children: [
      {
        path: "/permission/user/profile",
        name: "UserProfile",
        component: () => import("@/views/permission/user/profile.vue")
      }
    ]
  },
  // 按钮样式核对(设计 QA 页,本地路由无菜单):Element Plus 全变体集中展示,
  // 回归 src/style/beautify.scss 的全局按钮美化是否误伤 plain/dashed/text/link。
  {
    path: "/lab/button",
    component: Layout,
    meta: {
      title: "按钮样式核对",
      titleKey: "framework.buttonLab",
      showLink: false
    },
    children: [
      {
        path: "/lab/button",
        name: "ButtonLab",
        component: () => import("@/views/lab/index.vue")
      }
    ]
  },
  // 视觉令牌回归(设计 QA 页,本地路由无菜单):颜色/字阶/圆角/阴影/控件/表格/浮层/图表。
  {
    path: "/lab/visual",
    component: Layout,
    meta: {
      title: "视觉回归",
      titleKey: "framework.visualLab",
      showLink: false
    },
    children: [
      {
        path: "/lab/visual",
        name: "VisualLab",
        component: () => import("@/views/lab/visual.vue")
      }
    ]
  }
] satisfies Array<RouteConfigsTable>;
