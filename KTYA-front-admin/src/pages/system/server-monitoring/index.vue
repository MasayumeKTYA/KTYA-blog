<script setup lang="ts">
import { onMounted, ref } from "vue";
import { getServiceMonitorData } from "~/api/server";
interface SystemInfo {
  cpu: string;
  mem: string;
  disk: string;
  goMeme: string;
  goCpuUse: string;
  memoryInfoStat: {
    rss: string;
    vms: string;
    hwm: string;
    data: string;
    stack: string;
    locked: string;
    swap: string;
  };
}
const serverInfo = ref<SystemInfo>({
  cpu: "",
  mem: "",
  disk: "",
  goMeme: "",
  goCpuUse: "",
  memoryInfoStat: {
    rss: "",
    vms: "",
    hwm: "",
    data: "",
    stack: "",
    locked: "",
    swap: "",
  },
});
const loading = ref(true);

onMounted(async () => {
  const { data } = await getServiceMonitorData();
  serverInfo.value = data;
  loading.value = false;
});
</script>

<template>
  <page-container>
    <template #default>
      <div class="cpuSty">
        <a-card :bordered="false" style="width: 48%" :loading="loading">
          <template #title>
            <DashboardOutlined />
            CPU
          </template>

          <table class="tab">
            <thead>
              <tr>
                <th style="width: 50%">属性</th>
                <th style="width: 50%">值</th>
              </tr>
            </thead>
            <template v-if="serverInfo">
              <tbody>
                <!-- <tr>
                  <td><div>核心数</div></td>
                  <td>
                    <div>{{ serverInfo.cpu.cpuNum }}</div>
                  </td>
                </tr> -->

                <tr>
                  <td><div>系统使用率</div></td>
                  <td>
                    <div>{{ serverInfo.cpu }}</div>
                  </td>
                </tr>
              </tbody>
            </template>
          </table>
        </a-card>
        <a-card :bordered="false" style="width: 48%" :loading="loading">
          <template #title>
            <ProfileOutlined />
            内存
          </template>
          <table class="tab">
            <thead>
              <tr>
                <th style="width: 50%">属性</th>
                <th style="width: 50%">内存</th>
              </tr>
            </thead>
            <template v-if="serverInfo">
              <tbody>
                <tr>
                  <td><div>使用率</div></td>
                  <td>
                    <div>
                      {{ serverInfo.mem }}
                    </div>
                  </td>
                </tr>
              </tbody>
            </template>
          </table>
        </a-card>
      </div>
      <div style="margin-top: 1rem" class="cpuSty">
        <!-- <a-card :bordered="false" style="width: 98%" :loading="loading">
          <template #title>
            <DesktopOutlined />
            服务器信息
          </template>
          <table class="tab">
            <template v-if="serverInfo">
              <tbody>
                <tr style="border: none">
                  <td><div>服务器名称</div></td>
                  <td>
                    <div>{{ serverInfo.sys.computerName }}</div>
                  </td>
                  <td><div>操作系统</div></td>
                  <td>
                    <div>{{ serverInfo.sys.osName }}</div>
                  </td>
                </tr>
                <tr>
                  <td><div>服务器IP</div></td>
                  <td>
                    <div>{{ serverInfo.sys.computerIp }}</div>
                  </td>
                  <td><div>系统架构</div></td>
                  <td>
                    <div>{{ serverInfo.sys.osArch }}</div>
                  </td>
                </tr>
              </tbody>
            </template>
          </table>
        </a-card> -->
      </div>
      <div style="margin-top: 1rem" class="cpuSty">
        <a-card :bordered="false" style="width: 98%" :loading="loading">
          <template #title>
            <CoffeeOutlined />
            go使用情况
          </template>
          <table class="tab">
            <template v-if="serverInfo">
              <tbody>
                <tr style="border: none">
                  <td>
                    <div>cpu使用率{{ serverInfo.goCpuUse }}</div>
                  </td>
                  <td>
                    <div>内存使用率{{ serverInfo.goMeme }}</div>
                  </td>
                </tr>
              </tbody>
            </template>
          </table>
        </a-card>
      </div>
      <div style="margin-top: 1rem" class="cpuSty">
        <a-card :bordered="false" style="width: 98%" :loading="loading">
          <template #title>
            <InboxOutlined />
            磁盘状态
          </template>
          <table class="tab">
            <thead>
              <tr>
                <th>盘符路径</th>
                <th>文件系统</th>
                <th>盘符类型</th>
                <th>总大小</th>
                <th>可用大小</th>
                <th>已用大小</th>
                <th>已用百分比</th>
              </tr>
            </thead>
            <template v-if="serverInfo">
              <tbody>
                <template>
                  <tr>
                    <td>
                      <div>/</div>
                    </td>
                    <td>
                      <div></div>
                    </td>
                    <td>
                      <div></div>
                    </td>
                    <td>
                      <div>{{ serverInfo.disk }}</div>
                    </td>
                    <td>
                      <div>-</div>
                    </td>
                    <td>
                      <div>-</div>
                    </td>
                    <td>
                      <div>-</div>
                    </td>
                  </tr>
                </template>
              </tbody>
            </template>
          </table>
        </a-card>
      </div>
    </template>
  </page-container>
</template>

<style scoped lang="scss">
.cpuSty {
  display: flex;
  justify-content: space-around;

  .tab {
    width: 100%;
    text-align: left;
    font-size: 1rem;

    thead {
      tr {
        color: #909399;
        height: 3rem;
      }
    }
    tbody {
      tr {
        color: #606266;
        height: 3em;
        border-top: 1px solid #e8e8e8;
      }
    }
  }
}

:deep(.ant-card-body) {
  padding: 1rem 24px;
}
</style>
