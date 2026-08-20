<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">用户评价</h2>
        <p class="admin-page-subtitle">会员页口碑展示内容</p>
      </div>
      <el-button type="primary" @click="open()">新增评价</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="nickname" label="昵称" width="140" />
        <el-table-column prop="tag" label="标签" width="120" />
        <el-table-column prop="stars" label="星级" width="80" />
        <el-table-column prop="content" label="内容" min-width="220" show-overflow-tooltip />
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
    <el-dialog v-model="visible" title="评价" width="520px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="昵称"><el-input v-model="form.nickname" /></el-form-item>
        <el-form-item label="标签"><el-input v-model="form.tag" /></el-form-item>
        <el-form-item label="星级"><el-input-number v-model="form.stars" :min="1" :max="5" /></el-form-item>
        <el-form-item label="内容"><el-input v-model="form.content" type="textarea" :rows="3" /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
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
import { photoReviewApi } from '@/api/photo'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const form = reactive({ id: null, nickname: '', tag: '', stars: 5, content: '', sort: 1, status: 1 })

async function load() {
  loading.value = true
  try {
    rows.value = (await photoReviewApi.list()) || []
  } finally {
    loading.value = false
  }
}
async function persist(row) {
  await photoReviewApi.update(row.id, row)
  ElMessage.success('已更新')
}
function open(row) {
  Object.assign(form, row || { id: null, nickname: '', tag: '', stars: 5, content: '', sort: 1, status: 1 })
  visible.value = true
}
async function save() {
  saving.value = true
  try {
    if (form.id) await photoReviewApi.update(form.id, form)
    else await photoReviewApi.create(form)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}
async function remove(id) {
  await photoReviewApi.remove(id)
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
