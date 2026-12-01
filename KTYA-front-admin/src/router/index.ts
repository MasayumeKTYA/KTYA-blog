import { createRouter, createWebHistory } from "vue-router";
import staticRoutes from "./static-routes";

const router = createRouter({
  routes: [...staticRoutes],
  history: createWebHistory(import.meta.env.VITE_BASE_URL),
});

export default router;
