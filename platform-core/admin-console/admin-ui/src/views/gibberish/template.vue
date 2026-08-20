<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">语录模板</h2>
        <p class="admin-page-subtitle">C 端生成时随机抽取；可用 {topic} 占位</p>
      </div>
      <el-button type="primary" @click="open()">新增模板</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="categoryId" label="分类" width="120" />
        <el-table-column prop="body" label="正文" min-width="280" />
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
    <el-dialog v-model="visible" :title="isEdit ? '编辑模板' : '新增模板'" width="560px">
      <el-form :model="form" label-width="80px">
        <el-form-item v-if="!isEdit" label="ID"><el-input v-model="form.id" placeholder="可空，自动生成" /></el-form-item>
        <el-form-item label="分类"><el-input v-model="form.categoryId" placeholder="如 nonsense" /></el-form-item>
        <el-form-item label="正文"><el-input v-model="form.body" type="textarea" :rows="5" /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
        <el-form-item label="启用"><el-switch v-model="form.status" :active-value="1" :inactive-value="0" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>
<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { gibberishApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'
const rows = ref([])
const loading = ref(false)
const visible = ref(false)
const isEdit = ref(false)
const form = reactive({ id: '', categoryId: '', body: '', sort: 0, status: 1 })
async function load() {
  loading.value = true
  try { rows.value = (await gibberishApi.templates()) || [] }
  finally { loading.value = false }
}
async function persist(row) {
  await gibberishApi.updateTemplate(row.id, { status: row.status })
  ElMessage.success('已更新')
}
function open(row) {
  isEdit.value = !!row
  form.id = row?.id || ''
  form.categoryId = row?.categoryId || ''
  form.body = row?.body || ''
  form.sort = row?.sort ?? 0
  form.status = row?.status ?? 1
  visible.value = true
}
async function submit() {
  if (!form.body || (!isEdit.value && !form.categoryId)) {
    ElMessage.warning('分类和正文必填')
    return
  }
  if (isEdit.value) await gibberishApi.updateTemplate(form.id, { body: form.body, sort: form.sort, status: form.status })
  else await gibberishApi.createTemplate({ id: form.id, categoryId: form.categoryId, body: form.body, sort: form.sort, status: form.status })
  ElMessage.success('已保存')
  visible.value = false
  load()
}
async function remove(id) {
  await gibberishApi.deleteTemplate(id)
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
