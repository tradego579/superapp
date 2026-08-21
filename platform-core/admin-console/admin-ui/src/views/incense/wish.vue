<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">祈愿记录</h2>
        <p class="admin-page-subtitle">上柱香 C 端写下的心愿（jishijipu_admin.incense_wishes）</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="心愿/游客ID/香火" clearable />
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="ID" min-width="180" />
        <el-table-column prop="guestId" label="游客" width="140" />
        <el-table-column label="账号" width="100">
          <template #default="{ row }">{{ row.userId ? row.userId : '游客' }}</template>
        </el-table-column>
        <el-table-column prop="incenseName" label="香火" width="110" />
        <el-table-column prop="content" label="心愿" min-width="200" />
        <el-table-column label="场景" width="110">
          <template #default="{ row }">{{ sceneMap[row.scene] || row.scene }}</template>
        </el-table-column>
        <el-table-column prop="createdAt" label="时间" width="180" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { incenseApi, sceneMap } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'

const rows = ref([])
const loading = ref(false)
const query = reactive({ keyword: '' })

async function load() {
  loading.value = true
  try {
    rows.value = (await incenseApi.wishes({ keyword: query.keyword || undefined })) || []
  } finally {
    loading.value = false
  }
}
function reset() {
  query.keyword = ''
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
