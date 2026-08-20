<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">会员订单</h2>
        <p class="admin-page-subtitle">会员购买订单查询，退款走支付管理</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="订单号">
          <el-input v-model="query.orderNo" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" clearable placeholder="全部">
            <el-option v-for="(lab, k) in orderStatusMap" :key="k" :label="lab" :value="k" />
          </el-select>
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="orderNo" label="订单号" min-width="180" />
        <el-table-column prop="appId" label="App" width="140" />
        <el-table-column prop="userId" label="用户ID" width="110" />
        <el-table-column prop="planName" label="套餐" width="120" />
        <el-table-column prop="amount" label="金额" width="90" />
        <el-table-column prop="channel" label="渠道" width="100" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag size="small">{{ orderStatusMap[row.status] || row.status }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="下单时间" width="180" />
        <el-table-column prop="paidAt" label="支付时间" width="180" />
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.status === 'paid'"
              link
              type="warning"
              @click="$router.push('/payment/refunds')"
            >去退款</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { photoOrderApi, orderStatusMap } from '@/api/photo'

const rows = ref([])
const loading = ref(false)
const query = reactive({ orderNo: '', status: '' })

async function load() {
  loading.value = true
  try {
    rows.value = (await photoOrderApi.list({
      orderNo: query.orderNo || undefined,
      status: query.status || undefined,
    })) || []
  } finally {
    loading.value = false
  }
}
function reset() {
  query.orderNo = ''
  query.status = ''
  load()
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
