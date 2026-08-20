<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">心理测试</h2>
        <p class="admin-page-subtitle">关闭后 C 端测试列表不再展示</p>
      </div>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="emoji" label="" width="60" />
        <el-table-column prop="id" label="ID" width="120" />
        <el-table-column prop="name" label="名称" width="180" />
        <el-table-column prop="intro" label="简介" min-width="220" />
        <el-table-column prop="sort" label="排序" width="80" />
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
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { zodiacApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'
const rows = ref([])
const loading = ref(false)
async function load() {
  loading.value = true
  try { rows.value = (await zodiacApi.quizzes()) || [] }
  finally { loading.value = false }
}
async function persist(row) {
  await zodiacApi.updateQuiz(row.id, { status: row.status })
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
