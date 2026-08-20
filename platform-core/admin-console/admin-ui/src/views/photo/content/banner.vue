<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">Banner 管理</h2>
        <p class="admin-page-subtitle">首页 / 会员页轮播运营位</p>
      </div>
      <el-button type="primary" @click="open()">新增</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="title" label="标题" />
        <el-table-column prop="subtitle" label="副标题" />
        <el-table-column prop="link" label="跳转" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="() => persist(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-dialog v-model="visible" :title="form.id ? '编辑 Banner' : '新增 Banner'" width="500px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="标题"><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="副标题"><el-input v-model="form.subtitle" /></el-form-item>
        <el-form-item label="跳转"><el-input v-model="form.link" placeholder="/pages/..." /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">停用</el-radio>
          </el-radio-group>
        </el-form-item>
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
import { photoBannerApi } from '@/api/photo'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const form = reactive({ id: null, title: '', subtitle: '', image: '', link: '', sort: 1, status: 1 })

async function load() {
  loading.value = true
  try {
    rows.value = ((await photoBannerApi.list()) || []).sort((a, b) => a.sort - b.sort)
  } finally {
    loading.value = false
  }
}
async function persist(row) {
  await photoBannerApi.update(row.id, row)
  ElMessage.success('已更新')
}
function open(row) {
  Object.assign(form, row || { id: null, title: '', subtitle: '', image: '', link: '', sort: 1, status: 1 })
  visible.value = true
}
async function save() {
  saving.value = true
  try {
    if (form.id) await photoBannerApi.update(form.id, form)
    else await photoBannerApi.create(form)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}
async function remove(id) {
  await photoBannerApi.remove(id)
  ElMessage.success('已删除')
  await load()
}
onMounted(load)
</script>

<style scoped>
.admin-page-header { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
