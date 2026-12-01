// 获取服务监控数据
import { message } from "ant-design-vue";

export async function getServiceMonitorData() {
  return useGet("/sys").catch((msg) => message.warn(msg));
}
