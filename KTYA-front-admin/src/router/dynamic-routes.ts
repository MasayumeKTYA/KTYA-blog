import type { RouteRecordRaw } from "vue-router";

// export const ROOT_ROUTE_REDIRECT_PATH = '/dashboard'
export const ROOT_ROUTE_REDIRECT_PATH = "/blog/essay/list";
const Layout = () => import("~/layouts/index.vue");

export const rootRoute: RouteRecordRaw = {
  path: "/",
  name: "rootPath",
  redirect: ROOT_ROUTE_REDIRECT_PATH,
  component: Layout,
  children: [],
};

export default [] as RouteRecordRaw[];
