<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">订阅管理</h2>
        <p class="admin-page-subtitle">试用、连续包月签约与取消记录</p>
      </div>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="userId" label="用户ID" width="110" />
        <el-table-column prop="planName" label="套餐/规则" min-width="160" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">{{ vipStatusMap[row.status] || row.status }}</template>
        </el-table-column>
        <el-table-column prop="signedAt" label="签约时间" width="180" />
        <el-table-column prop="expireAt" label="到期时间" width="120" />
        <el-table-column prop="lastPayAt" label="最近扣款" width="160">
          <template #default="{ row }">{{ row.lastPayAt || '还未扣款' }}</template>
        </el-table-column>
        <el-table-column prop="renewPrice" label="续费价" width="90" />
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button
              v-if="row.status === 'trial' || row.status === 'active'"
              link
              type="danger"
              @click="cancel(row)"
            >取消订阅</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { photoSubscriptionApi, vipStatusMap } from '@/api/photo'

const rows = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    rows.value = (await photoSubscriptionApi.list()) || []
  } finally {
    loading.value = false
  }
}
async function cancel(row) {
  await ElMessageBox.confirm('确认协助用户取消订阅？到期后不再自动续费。', '取消订阅')
  await photoSubscriptionApi.cancel(row.id)
  ElMessage.success('已取消')
  await load()
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
