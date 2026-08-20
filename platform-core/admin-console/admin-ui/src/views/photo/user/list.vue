<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">C 端用户</h2>
        <p class="admin-page-subtitle">App 用户、会员状态与作品数（photo 库）</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="昵称/手机号/ID" clearable />
        </el-form-item>
        <el-form-item label="会员">
          <el-select v-model="query.vipStatus" clearable placeholder="全部">
            <el-option v-for="(lab, k) in vipStatusMap" :key="k" :label="lab" :value="k" />
          </el-select>
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="用户ID" width="120" />
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="phone" label="手机号" width="140" />
        <el-table-column label="会员状态" width="110">
          <template #default="{ row }">{{ vipStatusMap[row.vipStatus] || row.vipStatus }}</template>
        </el-table-column>
        <el-table-column prop="vipExpire" label="到期时间" width="160" />
        <el-table-column prop="photoCount" label="作品数" width="90" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="() => persist(row)" />
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="注册时间" width="180" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { photoUserApi, vipStatusMap } from '@/api/photo'
import { onAppChange } from '@/composables/onAppChange'

const rows = ref([])
const loading = ref(false)
const query = reactive({ keyword: '', vipStatus: '' })

async function load() {
  loading.value = true
  try {
    rows.value = (await photoUserApi.list({
      keyword: query.keyword || undefined,
      vipStatus: query.vipStatus || undefined,
    })) || []
  } finally {
    loading.value = false
  }
}
function reset() {
  query.keyword = ''
  query.vipStatus = ''
  load()
}
async function persist(row) {
  await photoUserApi.updateStatus(row.id, row.status)
  ElMessage.success('已更新')
}
onMounted(load)
onAppChange(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
