<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">会员套餐</h2>
        <p class="admin-page-subtitle">试用 / 周卡 / 包月 / 年费 / 终身价格与续费规则</p>
      </div>
      <el-button type="primary" @click="open()">新增套餐</el-button>
    </div>
    <el-card>
      <el-table :data="rows" border v-loading="loading">
        <el-table-column prop="name" label="名称" />
        <el-table-column label="类型" width="110">
          <template #default="{ row }">{{ planTypeMap[row.type] || row.type }}</template>
        </el-table-column>
        <el-table-column prop="price" label="售价(元)" width="100" />
        <el-table-column prop="originPrice" label="原价" width="90" />
        <el-table-column prop="trialDays" label="试用天数" width="100" />
        <el-table-column prop="renewPrice" label="续费价" width="90" />
        <el-table-column prop="badge" label="角标" width="120" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-switch v-model="row.status" :active-value="1" :inactive-value="0" @change="() => persist(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140">
          <template #default="{ row }">
            <el-button link type="primary" @click="open(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
    <el-dialog v-model="visible" :title="form.id ? '编辑套餐' : '新增套餐'" width="520px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="名称"><el-input v-model="form.name" /></el-form-item>
        <el-form-item label="编码"><el-input v-model="form.code" placeholder="week/month/year" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="form.type">
            <el-option v-for="(lab, k) in planTypeMap" :key="k" :label="lab" :value="k" />
          </el-select>
        </el-form-item>
        <el-form-item label="售价"><el-input-number v-model="form.price" :min="0" :step="0.01" /></el-form-item>
        <el-form-item label="原价"><el-input-number v-model="form.originPrice" :min="0" /></el-form-item>
        <el-form-item label="试用天数"><el-input-number v-model="form.trialDays" :min="0" /></el-form-item>
        <el-form-item label="续费价"><el-input-number v-model="form.renewPrice" :min="0" /></el-form-item>
        <el-form-item label="角标"><el-input v-model="form.badge" placeholder="如：最受欢迎" /></el-form-item>
        <el-form-item label="每日价文案"><el-input v-model="form.tip" placeholder="如：0.56元/天" /></el-form-item>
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
import { photoPlanApi, planTypeMap } from '@/api/photo'

const rows = ref([])
const loading = ref(false)
const saving = ref(false)
const visible = ref(false)
const form = reactive({
  id: null, code: '', name: '', type: 'month', price: 16.9, originPrice: 29.9,
  trialDays: 0, renewPrice: 16.9, badge: '', tip: '', sort: 1, status: 1,
})

async function load() {
  loading.value = true
  try {
    rows.value = ((await photoPlanApi.list()) || []).sort((a, b) => a.sort - b.sort)
  } finally {
    loading.value = false
  }
}
async function persist(row) {
  await photoPlanApi.update(row.id, row)
  ElMessage.success('已更新')
}
function open(row) {
  Object.assign(form, row || {
    id: null, code: '', name: '', type: 'month', price: 16.9, originPrice: 29.9,
    trialDays: 0, renewPrice: 16.9, badge: '', tip: '', sort: 1, status: 1,
  })
  visible.value = true
}
async function save() {
  saving.value = true
  try {
    if (form.id) await photoPlanApi.update(form.id, form)
    else await photoPlanApi.create(form)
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
.admin-page-header { margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center; }
.admin-page-title { font-size: 22px; margin: 0 0 6px; color: #1e293b; }
.admin-page-subtitle { margin: 0; color: #64748b; font-size: 13px; }
</style>
