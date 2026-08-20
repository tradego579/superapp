<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">十二星座</h2>
        <p class="admin-page-subtitle">关闭后 C 端不再展示该星座</p>
      </div>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="symbol" label="" width="60" />
        <el-table-column prop="name" label="名称" width="110" />
        <el-table-column prop="dates" label="日期" width="130" />
        <el-table-column prop="element" label="元素" width="80" />
        <el-table-column prop="ruler" label="守护星" width="110" />
        <el-table-column prop="personality" label="性格" min-width="240" show-overflow-tooltip />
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
  try { rows.value = (await zodiacApi.signs()) || [] }
  finally { loading.value = false }
}
async function persist(row) {
  await zodiacApi.updateSign(row.id, { status: row.status })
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
