<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">站内信</h2>
        <p class="admin-page-subtitle">向 App「我的-站内信」推送消息</p>
      </div>
      <el-button type="primary" @click="open()">发送站内信</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="content" label="内容" show-overflow-tooltip />
        <el-table-column prop="target" label="对象" width="100">
          <template #default="{ row }">{{ row.target === 'all' ? '全部用户' : row.target }}</template>
        </el-table-column>
        <el-table-column prop="createdAt" label="发送时间" width="180" />
      </el-table>
    </el-card>
    <el-dialog v-model="visible" title="发送站内信" width="520px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="内容"><el-input v-model="form.content" type="textarea" :rows="4" /></el-form-item>
        <el-form-item label="对象">
          <el-radio-group v-model="form.target">
            <el-radio label="all">全部用户</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">发送</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { photoInboxApi } from '@/api/photo'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const form = reactive({ title: '', content: '', target: 'all' })

async function load() {
  loading.value = true
  try {
    rows.value = (await photoInboxApi.list()) || []
  } finally {
    loading.value = false
  }
}
function open() {
  Object.assign(form, { title: '', content: '', target: 'all' })
  visible.value = true
}
async function save() {
  if (!form.title) return ElMessage.warning('请填写标题')
  saving.value = true
  try {
    await photoInboxApi.create(form)
    visible.value = false
    ElMessage.success('已发送')
    await load()
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
