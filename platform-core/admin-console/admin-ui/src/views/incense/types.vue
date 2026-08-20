<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">香火品类</h2>
        <p class="admin-page-subtitle">C 端可选的香/烛；关闭后用户端不再展示</p>
      </div>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="emoji" label="" width="60" />
        <el-table-column prop="name" label="名称" width="120" />
        <el-table-column prop="durationSec" label="时长(秒)" width="110" />
        <el-table-column prop="blessing" label="祝词" min-width="200" />
        <el-table-column prop="scene" label="场景" width="110" />
        <el-table-column label="启用" width="90">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="() => persist(row)" />
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { incenseApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'

const rows = ref([])
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    rows.value = (await incenseApi.types()) || []
  } finally {
    loading.value = false
  }
}
async function persist(row) {
  await incenseApi.updateType(row.id, { status: row.status })
  ElMessage.success('已更新')
}
onMounted(load)
onAppChange(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
