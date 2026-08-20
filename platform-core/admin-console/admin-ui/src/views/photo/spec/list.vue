<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">规格管理</h2>
        <p class="admin-page-subtitle">像素/冲印尺寸/默认底色，配置后 App 实时可见</p>
      </div>
      <el-button type="primary" @click="open()">新增规格</el-button>
    </div>
    <el-card>
      <app-search-form :model="query" @search="load" @reset="reset">
        <el-form-item label="分类">
          <el-select v-model="query.categoryId" clearable placeholder="全部">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="名称/编码" clearable />
        </el-form-item>
      </app-search-form>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="name" label="名称" width="120" />
        <el-table-column prop="code" label="编码" width="120" />
        <el-table-column label="分类" width="110">
          <template #default="{ row }">{{ catName(row.categoryId) }}</template>
        </el-table-column>
        <el-table-column label="像素" width="120">
          <template #default="{ row }">{{ row.pixelW }}×{{ row.pixelH }}</template>
        </el-table-column>
        <el-table-column label="冲印(mm)" width="120">
          <template #default="{ row }">{{ row.printW }}×{{ row.printH }}</template>
        </el-table-column>
        <el-table-column prop="defaultBg" label="默认底色" width="100" />
        <el-table-column prop="dpi" label="DPI" width="80" />
        <el-table-column label="热门" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.isHot" type="warning" size="small">热门</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '上架' : '下架' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
            <el-popconfirm title="确认删除？" @confirm="remove(row.id)">
              <template #reference><el-button link type="danger">删除</el-button></template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="visible" :title="form.id ? '编辑规格' : '新增规格'" width="560px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="form.code" /></el-form-item>
        <el-form-item label="分类">
          <el-select v-model="form.categoryId" style="width: 100%">
            <el-option v-for="c in categories" :key="c.id" :label="c.name" :value="c.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="像素宽高">
          <el-input-number v-model="form.pixelW" :min="1" /> ×
          <el-input-number v-model="form.pixelH" :min="1" />
        </el-form-item>
        <el-form-item label="冲印 mm">
          <el-input-number v-model="form.printW" :min="1" /> ×
          <el-input-number v-model="form.printH" :min="1" />
        </el-form-item>
        <el-form-item label="默认底色">
          <el-select v-model="form.defaultBg">
            <el-option label="蓝" value="blue" />
            <el-option label="白" value="white" />
            <el-option label="红" value="red" />
          </el-select>
        </el-form-item>
        <el-form-item label="DPI"><el-input-number v-model="form.dpi" :min="72" /></el-form-item>
        <el-form-item label="热门"><el-switch v-model="form.isHot" :active-value="1" :inactive-value="0" /></el-form-item>
        <el-form-item label="排序"><el-input-number v-model="form.sort" :min="0" /></el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">上架</el-radio>
            <el-radio :label="0">下架</el-radio>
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
import { photoCategoryApi, photoSpecApi } from '@/api/photo'

const categories = ref([])
const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const query = reactive({ categoryId: '', keyword: '' })
const form = reactive({
  id: null, name: '', code: '', categoryId: null, pixelW: 295, pixelH: 413,
  printW: 25, printH: 35, defaultBg: 'blue', dpi: 300, isHot: 0, sort: 1, status: 1,
})

function catName(id) {
  return categories.value.find((c) => c.id === id)?.name || '-'
}
async function load() {
  loading.value = true
  try {
    categories.value = (await photoCategoryApi.list()) || []
    rows.value = (await photoSpecApi.list({
      categoryId: query.categoryId || undefined,
      keyword: query.keyword || undefined,
    })) || []
  } finally {
    loading.value = false
  }
}
function reset() {
  query.categoryId = ''
  query.keyword = ''
  load()
}
function open(row) {
  Object.assign(form, row || {
    id: null, name: '', code: '', categoryId: categories.value[0]?.id || null,
    pixelW: 295, pixelH: 413, printW: 25, printH: 35, defaultBg: 'blue', dpi: 300, isHot: 0, sort: 1, status: 1,
  })
  visible.value = true
}
async function save() {
  if (!form.name || !form.code) return ElMessage.warning('请填写名称和编码')
  saving.value = true
  try {
    if (form.id) await photoSpecApi.update(form.id, form)
    else await photoSpecApi.create(form)
    visible.value = false
    ElMessage.success('已保存')
    await load()
  } finally {
    saving.value = false
  }
}
async function remove(id) {
  await photoSpecApi.remove(id)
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
