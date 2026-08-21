<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">注册用户</h2>
        <p class="admin-page-subtitle">{{ appStore.currentApp?.name || '当前 App' }} 在 auth-center 的注册用户（jishijipu_admin.users）</p>
      </div>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="手机号 / 昵称" clearable />
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="ID" width="90" />
        <el-table-column prop="phone" label="手机号" width="140" />
        <el-table-column prop="nickname" label="昵称" min-width="140" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">{{ row.status === 1 ? '正常' : '禁用' }}</template>
        </el-table-column>
        <el-table-column prop="createdAt" label="注册时间" width="180" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { appUserApi } from '@/api/apps'
import { useAppStore } from '@/store/app'
import { onAppChange } from '@/composables/onAppChange'

const appStore = useAppStore()
const rows = ref([])
const loading = ref(false)
const query = reactive({ keyword: '' })

async function load() {
  loading.value = true
  try {
    rows.value = (await appUserApi.list({ keyword: query.keyword || undefined })) || []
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
