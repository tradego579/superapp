<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">媒体录入</h2>
        <p class="admin-page-subtitle">投放渠道开户公司，供生成媒体链接时选择</p>
      </div>
      <el-button type="primary" @click="open()">添加媒体公司</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column label="媒体名称" min-width="160">
          <template #default="{ row }">{{ mediaLabel(row.mediaName) }}</template>
        </el-table-column>
        <el-table-column prop="companyName" label="开户公司" min-width="200" />
        <el-table-column prop="address" label="地址" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">{{ row.address || '—' }}</template>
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
    <el-dialog v-model="visible" :title="form.id ? '编辑媒体公司' : '添加媒体公司'" width="560px">
      <el-form :model="form" label-width="120px">
        <el-form-item label="媒体名称" required>
          <el-select v-model="form.mediaName" placeholder="请选择媒体名称" style="width: 100%">
            <el-option v-for="o in MEDIA_OPTIONS" :key="o.value" :label="o.label" :value="o.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="开户公司" required>
          <el-input v-model="form.companyName" placeholder="请输入开户公司" />
        </el-form-item>
        <el-form-item label="版权信息/备案号">
          <el-input v-model="form.copyright" placeholder="如：苏ICP备2025187202号-1" />
        </el-form-item>
        <el-form-item label="地址">
          <el-input v-model="form.address" type="textarea" :rows="3" placeholder="可选" />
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
import { MEDIA_OPTIONS, mediaLabel, mediaCompanyApi } from '@/api/media'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
const form = reactive({ id: null, mediaName: '', companyName: '', copyright: '', address: '' })

function formatTime(t) {
  if (!t) return '—'
  return String(t).replace('T', ' ').slice(0, 19)
}
function blank() {
  return { id: null, mediaName: '', companyName: '', copyright: '', address: '' }
}
async function load() {
  loading.value = true
  try {
    const data = await mediaCompanyApi.list({ page: page.value, pageSize: pageSize.value })
    rows.value = data?.list || []
    total.value = data?.total || 0
  } finally {
    loading.value = false
  }
}
function open(row) {
  Object.assign(form, row ? { ...row } : blank())
  visible.value = true
}
async function save() {
  if (!form.mediaName || !form.companyName) {
    ElMessage.warning('请填写媒体名称和开户公司')
    return
  }
  saving.value = true
  try {
    if (form.id) await mediaCompanyApi.update(form.id, form)
    else await mediaCompanyApi.create(form)
    visible.value = false
    ElMessage.success(form.id ? '编辑成功' : '添加成功')
    await load()
  } finally {
    saving.value = false
  }
}
async function onStatus(row, status) {
  await mediaCompanyApi.status(row.id, status)
  ElMessage.success(status === 1 ? '已启用' : '已停用')
}
async function remove(id) {
  await mediaCompanyApi.remove(id)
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
</style>
