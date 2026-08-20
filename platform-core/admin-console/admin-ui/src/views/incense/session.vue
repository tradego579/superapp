<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">上香会话</h2>
        <p class="admin-page-subtitle">点燃记录与燃烧进度</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="状态">
          <el-select v-model="query.status" clearable placeholder="全部">
            <el-option label="燃烧中" value="burning" />
            <el-option label="已燃尽" value="done" />
          </el-select>
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="会话ID" min-width="180" />
        <el-table-column prop="guestId" label="游客" width="140" />
        <el-table-column prop="incenseName" label="香火" width="110" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'done' ? 'success' : 'warning'" size="small">
              {{ row.status === 'done' ? '已燃尽' : '燃烧中' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="进度" width="140">
          <template #default="{ row }">{{ Math.round((row.progress || 0) * 100) }}%</template>
        </el-table-column>
        <el-table-column prop="startedAt" label="开始" width="180" />
        <el-table-column prop="endsAt" label="结束" width="180" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { incenseApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'

const rows = ref([])
const loading = ref(false)
const query = reactive({ status: '' })

async function load() {
  loading.value = true
  try {
    rows.value = (await incenseApi.sessions({ status: query.status || undefined })) || []
  } finally {
    loading.value = false
  }
}
function reset() {
  query.status = ''
  load()
}
onMounted(load)
onAppChange(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
