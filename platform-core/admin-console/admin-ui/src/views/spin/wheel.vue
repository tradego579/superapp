<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">转盘模板</h2>
        <p class="admin-page-subtitle">内置与用户自定义转盘；关闭后 C 端不再展示</p>
      </div>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="id" label="ID" width="140" />
        <el-table-column prop="name" label="名称" width="140" />
        <el-table-column label="选项" min-width="240">
          <template #default="{ row }">{{ (row.items || []).join(' / ') }}</template>
        </el-table-column>
        <el-table-column label="来源" width="90">
          <template #default="{ row }">{{ row.builtin ? '内置' : '用户' }}</template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="启用" width="90">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="() => persist(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="90" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="visible" title="编辑转盘" width="480px">
      <el-form :model="form" label-width="80px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="选项">
          <el-input v-model="form.itemText" type="textarea" :rows="6" placeholder="每行一个选项" />
        </el-form-item>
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
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { spinApi } from '@/api/apps'
import { onAppChange } from '@/composables/onAppChange'

const rows = ref([])
const loading = ref(false)
const visible = ref(false)
const form = reactive({ id: '', name: '', itemText: '', sort: 0, status: 1 })

async function load() {
  loading.value = true
  try { rows.value = (await spinApi.wheels()) || [] }
  finally { loading.value = false }
}
async function persist(row) {
  await spinApi.updateWheel(row.id, { status: row.status })
  ElMessage.success('已更新')
}
function open(row) {
  form.id = row.id
  form.name = row.name
  form.itemText = (row.items || []).join('\n')
  form.sort = row.sort ?? 0
  form.status = row.status ?? 1
  visible.value = true
}
async function submit() {
  const items = form.itemText.split(/[\n,，]/).map((s) => s.trim()).filter(Boolean)
  if (!form.name || items.length < 2) {
    ElMessage.warning('名称和至少 2 个选项必填')
    return
  }
  await spinApi.updateWheel(form.id, { name: form.name, items, sort: form.sort, status: form.status })
  ElMessage.success('已保存')
  visible.value = false
  load()
}
onMounted(load)
onAppChange(load)
</script>
<style scoped>
.admin-page-header { margin-bottom: 16px; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
