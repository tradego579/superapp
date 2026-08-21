<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">检测记录</h2>
        <p class="admin-page-subtitle">C 端扫脸评估结果（jishijipu_admin.health_scans）</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="游客ID / 报告" clearable />
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="guestId" label="游客" width="140" />
        <el-table-column label="账号" width="100">
          <template #default="{ row }">{{ row.userId ? row.userId : '游客' }}</template>
        </el-table-column>
        <el-table-column prop="heartRate" label="心率" width="80" />
        <el-table-column label="血压" width="110">
          <template #default="{ row }">{{ row.systolic }}/{{ row.diastolic }}</template>
        </el-table-column>
        <el-table-column prop="glucose" label="血糖" width="80" />
        <el-table-column prop="stress" label="压力" width="70" />
        <el-table-column prop="status" label="状态" width="90" />
        <el-table-column prop="report" label="AI 解读" min-width="240" />
        <el-table-column prop="startedAt" label="时间" width="180" />
      </el-table>
    </el-card>
  </div>
</template>
<script setup>
import { reactive, ref, onMounted } from 'vue'
import { healthApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'
const rows = ref([])
const loading = ref(false)
const query = reactive({ keyword: '' })
async function load() {
  loading.value = true
  try { rows.value = (await healthApi.scans({ keyword: query.keyword || undefined })) || [] }
  finally { loading.value = false }
}
function reset() { query.keyword = ''; load() }
onMounted(load)
onAppChange(load)
</script>
<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
