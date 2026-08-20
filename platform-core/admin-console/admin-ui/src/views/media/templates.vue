<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">媒体模版</h2>
        <p class="admin-page-subtitle">落地页 URL，生成投放链接时会拼上 ?code=短链</p>
      </div>
      <el-button type="primary" @click="open()">添加模版</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="templateName" label="模版名称" min-width="180" />
        <el-table-column label="模版 URL" min-width="280">
          <template #default="{ row }">
            <a :href="row.templateUrl" target="_blank" rel="noopener noreferrer">{{ row.templateUrl }}</a>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="110">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="(v) => onStatus(row, v)" />
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="180">
          <template #default="{ row }">{{ formatTime(row.createdAt) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
            <el-popconfirm title="确定删除？" @confirm="remove(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      <el-pagination
        class="pager"
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="load"
      />
    </el-card>
    <el-dialog v-model="visible" :title="form.id ? '编辑模版' : '添加模版'" width="560px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="模版名称" required>
          <el-input v-model="form.templateName" placeholder="请输入模版名称" />
        </el-form-item>
        <el-form-item label="模版 URL" required>
          <el-input v-model="form.templateUrl" placeholder="https://..." />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { mediaTemplateApi } from '@/api/media'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const form = reactive({ id: null, templateName: '', templateUrl: '' })

function formatTime(t) {
  if (!t) return '—'
  return String(t).replace('T', ' ').slice(0, 19)
}
async function load() {
  loading.value = true
  try {
    const data = await mediaTemplateApi.list({ page: page.value, pageSize: pageSize.value })
    rows.value = data?.list || []
    total.value = data?.total || 0
  } finally {
    loading.value = false
  }
}
function open(row) {
  Object.assign(form, row ? { ...row } : { id: null, templateName: '', templateUrl: '' })
  visible.value = true
}
async function save() {
  if (!form.templateName || !form.templateUrl) {
    ElMessage.warning('请填写模版名称和 URL')
    return
  }
  saving.value = true
  try {
    if (form.id) await mediaTemplateApi.update(form.id, form)
    else await mediaTemplateApi.create(form)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}
async function onStatus(row, status) {
  await mediaTemplateApi.status(row.id, status)
  ElMessage.success(status === 1 ? '已启用' : '已停用')
}
async function remove(id) {
  await mediaTemplateApi.remove(id)
  ElMessage.success('已删除')
  await load()
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
.pager { margin-top: 16px; justify-content: flex-end; }
a { color: #4f46e5; }
</style>
