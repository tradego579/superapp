<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">指标项</h2>
        <p class="admin-page-subtitle">C 端测一测展示的健康指标；关闭后用户端不再展示</p>
      </div>
      <el-button type="primary" @click="open()">新增指标</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="emoji" label="" width="60" />
        <el-table-column prop="id" label="ID" width="140" />
        <el-table-column prop="name" label="名称" width="120" />
        <el-table-column prop="unit" label="单位" width="90" />
        <el-table-column prop="hint" label="说明" min-width="180" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="启用" width="90">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="() => persist(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="visible" :title="form.id && isEdit ? '编辑指标' : '新增指标'" width="480px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="ID"><el-input v-model="form.id" :disabled="isEdit" placeholder="如 spo2" /></el-form-item>
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="单位"><el-input v-model="form.unit" /></el-form-item>
        <el-form-item label="图标"><el-input v-model="form.emoji" /></el-form-item>
        <el-form-item label="说明"><el-input v-model="form.hint" /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
<script setup>
import { ref, onMounted, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { healthApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'
const rows = ref([])
const loading = ref(false)
const visible = ref(false)
const isEdit = ref(false)
const form = reactive({ id: '', name: '', unit: '', emoji: '', hint: '', sort: 0, status: 1 })
async function load() {
  loading.value = true
  try { rows.value = (await healthApi.metrics()) || [] }
  finally { loading.value = false }
}
async function persist(row) {
  await healthApi.updateMetric(row.id, { status: row.status })
  ElMessage.success('已更新')
}
function open(row) {
  isEdit.value = !!row
  form.id = row?.id || ''
  form.name = row?.name || ''
  form.unit = row?.unit || ''
  form.emoji = row?.emoji || ''
  form.hint = row?.hint || ''
  form.sort = row?.sort ?? 0
  form.status = row?.status ?? 1
  visible.value = true
}
async function submit() {
  if (!form.id || !form.name) {
    ElMessage.warning('ID 和名称必填')
    return
  }
  const payload = { name: form.name, unit: form.unit, emoji: form.emoji, hint: form.hint, sort: form.sort, status: form.status }
  if (isEdit.value) await healthApi.updateMetric(form.id, payload)
  else await healthApi.createMetric({ id: form.id, ...payload })
  ElMessage.success('已保存')
  visible.value = false
  load()
}
async function remove(id) {
  await healthApi.deleteMetric(id)
  ElMessage.success('已删除')
  load()
}
onMounted(load)
onAppChange(load)
</script>
<style scoped>
.admin-page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
