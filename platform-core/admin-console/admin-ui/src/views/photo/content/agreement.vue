<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">协议文案</h2>
        <p class="admin-page-subtitle">用户协议、隐私、会员协议、ICP 等</p>
      </div>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="title" label="标题" width="160" />
        <el-table-column prop="type" label="类型" width="120" />
        <el-table-column prop="version" label="版本" width="90" />
        <el-table-column prop="updatedAt" label="更新时间" width="140" />
        <el-table-column prop="content" label="摘要" show-overflow-tooltip />
        <el-table-column label="操作" width="100">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-dialog v-model="visible" title="编辑协议" width="640px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="版本"><el-input v-model="form.version" /></el-form-item>
        <el-form-item label="正文"><el-input v-model="form.content" type="textarea" :rows="10" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { photoAgreementApi } from '@/api/photo'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const form = reactive({ id: null, type: '', title: '', version: '', content: '', updatedAt: '' })

async function load() {
  loading.value = true
  try {
    rows.value = (await photoAgreementApi.list()) || []
  } finally {
    loading.value = false
  }
}
function open(row) {
  Object.assign(form, row)
  visible.value = true
}
async function save() {
  saving.value = true
  try {
    await photoAgreementApi.update(form.id, form)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
