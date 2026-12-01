<script setup lang="ts">
import { message, TablePaginationConfig } from "ant-design-vue";

import { getViewAddress } from "@/api/log/operate";
interface searchDataType {
  createTime: [string, string];
}
const searchData = reactive<searchDataType>({
  createTime: ["", ""],
});

const columns: any = [
  {
    title: "访问标识",
    dataIndex: "id",
    align: "center",
  },
  {
    title: "访问ip地址",
    dataIndex: "address",
    align: "center",
  },
  {
    title: "访问真实地址",
    dataIndex: "province",
    align: "center",
  },
  {
    title: "访问时间",
    dataIndex: "createTime",
    align: "center",
  },
];
interface tableDataType {
  id: string;
  address: string;
  provice: string;
  createTime: string;
}
const tableData = ref<tableDataType[]>([]);

const loading = ref(false);

onMounted(() => {
  onFinish();
});

const page = reactive({
  total: 0,
  // 当前页
  current: 1,
  pageSize: 10,
});

// 分页配置
function pageChange(pagination: TablePaginationConfig) {
  page.current = pagination.current!;
  page.pageSize = pagination.pageSize!;
  onFinish();
}

async function onFinish() {
  console.log(searchData);
  const params = {
    startTime: searchData.createTime[0] || "",
    endTime: searchData.createTime[1] || "",
    pageNum: page.current,
    pageSize: page.pageSize,
  };
  console.log(params);

  const res = await getViewAddress(params);
  tableData.value = res.data.page;
  page.total = res.data.total;
}
</script>

<template>
  <layout
    :form-state="searchData"
    @update:refresh-func="onFinish"
    @update:on-finish="onFinish"
  >
    <template #form-items>
      <a-form-item label="访问时间" name="time">
        <a-range-picker
          v-model:value="searchData.createTime"
          placement="topLeft"
          valueFormat="YYYY-MM-DD"
          :placeholder="['开始时间', '结束时间']"
          style="width: 250px"
        />
      </a-form-item>
    </template>
    <template #operate-btn>
      <a-button class="orange" @click="message.warn('别点了，有空再写')">
        <template #icon>
          <VerticalAlignBottomOutlined />
        </template>
        导出
      </a-button>
    </template>
    <template #table-content>
      <a-table
        :columns="columns"
        :data-source="tableData"
        :loading="loading"
        :row-key="(record) => record.id"
        size="small"
        :pagination="{ total: page.total }"
        @change="pageChange"
      >
      </a-table>
    </template>
  </layout>
</template>

<style scoped lang="scss">
.log-detail {
  display: flex;
  flex-direction: column;
  // 文本自动换行
  word-break: break-all;
  div {
    display: flex;
    margin-top: 1rem;
    @media (max-width: 768px) {
      display: block;
    }
    div {
      display: flex;
      width: 100%;
      label {
        font-weight: bold;
        width: 7em;
        font-size: 1rem;
      }
      div {
        margin-top: 0;
      }
    }
  }
}
</style>
