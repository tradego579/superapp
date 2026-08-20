<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">制作任务</h2>
        <p class="admin-page-subtitle">证件照生成记录（photo_records）</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="状态">
          <el-select v-model="query.status" clearable placeholder="全部">
            <el-option v-for="(lab, k) in taskStatusMap" :key="k" :label="lab" :value="k" />
          </el-select>
        </el-form-item>
        <el-form-item label="用户ID">
          <el-input v-model="query.userId" clearable />
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="任务ID" min-width="160" />
        <el-table-column prop="userId" label="用户ID" width="110" />
        <el-table-column prop="specName" label="规格" width="100" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'success' ? 'success' : row.status === 'failed' ? 'danger' : 'warning'" size="small">
              {{ taskStatusMap[row.status] || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="processMs" label="耗时(ms)" width="100" />
        <el-table-column prop="failReason" label="失败原因" min-width="160" />
        <el-table-column prop="createdAt" label="创建时间" width="180" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { photoTaskApi, taskStatusMap } from '@/api/photo'

const all = ref([])
const rows = ref([])
const loading = ref(false)
const query = reactive({ status: '', userId: '' })

async function load() {
  loading.value = true
  try {
    all.value = (await photoTaskApi.list()) || []
    filterRows()
  } finally {
    loading.value = false
  }
}
function filterRows() {
  let list = all.value
  if (query.status) list = list.filter((x) => x.status === query.status)
  if (query.userId) list = list.filter((x) => String(x.userId).includes(query.userId))
  rows.value = list
}
function reset() {
  query.status = ''
  query.userId = ''
  filterRows()
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
