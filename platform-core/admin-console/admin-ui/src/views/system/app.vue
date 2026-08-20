<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">应用管理</h2>
        <p class="admin-page-subtitle">登记后台可切换管理的 App；新增后会出现在顶部切换器</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新增应用</el-button>
    </div>

    <el-card>
      <el-table :data="rows" v-loading="loading" border>
        <el-table-column prop="id" label="App ID" width="180" />
        <el-table-column prop="name" label="名称" width="160" />
        <el-table-column label="类型" width="130">
          <template #default="{ row }">{{ kindLabel(row.kind) }}</template>
        </el-table-column>
        <el-table-column prop="tagline" label="简介" min-width="180" />
        <el-table-column prop="h5Url" label="H5 地址" min-width="200" show-overflow-tooltip />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">
              {{ row.status === 1 ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link :disabled="!row.h5Url" @click="preview(row)">预览</el-button>
            <el-button type="primary" link :icon="Edit" @click="openDialog(row)">编辑</el-button>
            <el-popconfirm v-if="!isBuiltin(row.id)" title="确认删除？" @confirm="remove(row.id)">
              <template #reference>
                <el-button type="danger" link :icon="Delete">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="visible" :title="isEdit ? '编辑应用' : '新增应用'" width="520px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px">
        <el-form-item label="App ID" prop="id">
          <el-input v-model="form.id" :disabled="isEdit" placeholder="如 health-recorder" />
        </el-form-item>
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" placeholder="如 健康记录仪" />
        </el-form-item>
        <el-form-item label="类型" prop="kind">
          <el-select v-model="form.kind" style="width: 100%">
            <el-option label="证件照" value="photo" />
            <el-option label="上柱香" value="incense" />
            <el-option label="健康记录仪" value="health" />
            <el-option label="大转盘" value="spin" />
            <el-option label="胡言乱语" value="gibberish" />
            <el-option label="星座运势" value="zodiac" />
            <el-option label="通用" value="generic" />
          </el-select>
        </el-form-item>
        <el-form-item label="简介">
          <el-input v-model="form.tagline" placeholder="切换器旁展示的一句话" />
        </el-form-item>
        <el-form-item label="H5 地址">
          <el-input v-model="form.h5Url" placeholder="如 http://127.0.0.1:3040/" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">停用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="visible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'
import { appsApi } from '@/api/apps'
import { useAppStore } from '@/store/app'

const builtinIds = ['photo-idphoto', 'incense-wish', 'health-recorder', 'spin-decide', 'gibberish-gen', 'zodiac-fortune']
const kindMap = { photo: '证件照', incense: '上柱香', health: '健康记录仪', spin: '大转盘', gibberish: '胡言乱语', zodiac: '星座运势', generic: '通用' }
const kindLabel = (k) => kindMap[k] || k
const isBuiltin = (id) => builtinIds.includes(id)

const appStore = useAppStore()
const rows = ref([])
const loading = ref(false)
const visible = ref(false)
const isEdit = ref(false)
const submitting = ref(false)
const formRef = ref()
const form = reactive({
  id: '',
  name: '',
  kind: 'health',
  tagline: '',
  h5Url: '',
  sort: 0,
  status: 1,
})
const rules = {
  id: [{ required: true, message: '请输入 App ID', trigger: 'blur' }],
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  kind: [{ required: true, message: '请选择类型', trigger: 'change' }],
}

async function refreshSwitcher() {
  try {
    const data = await appsApi.list()
    appStore.setAppList(data?.list || [])
  } catch (e) {
    console.warn('refresh switcher failed', e)
  }
}

async function load() {
  loading.value = true
  try {
    const data = await appsApi.manageList()
    rows.value = data?.list || []
  } finally {
    loading.value = false
  }
}

function openDialog(row) {
  isEdit.value = !!row
  form.id = row?.id || ''
  form.name = row?.name || ''
  form.kind = row?.kind || 'health'
  form.tagline = row?.tagline || ''
  form.h5Url = row?.h5Url || ''
  form.sort = row?.sort ?? 0
  form.status = row?.status ?? 1
  visible.value = true
}

async function submit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    const payload = {
      name: form.name,
      kind: form.kind,
      tagline: form.tagline,
      h5Url: form.h5Url,
      sort: form.sort,
      status: form.status,
    }
    if (isEdit.value) {
      await appsApi.update(form.id, payload)
      ElMessage.success('已更新')
    } else {
      await appsApi.create({ id: form.id, ...payload })
      ElMessage.success('已新增，可在顶部切换器管理')
    }
    visible.value = false
    await load()
    await refreshSwitcher()
  } catch (e) {
    console.error(e)
  } finally {
    submitting.value = false
  }
}

async function remove(id) {
  await appsApi.delete(id)
  ElMessage.success('已删除')
  await load()
  await refreshSwitcher()
}

function preview(row) {
  appStore.openH5Preview(row.id)
}

onMounted(load)
</script>

<style scoped>
.admin-page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 24px; }
.admin-page-title { font-size: 24px; color: #1e293b; margin: 0 0 8px; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 14px; }
</style>
