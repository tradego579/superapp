<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">发票管理</h2>
        <p class="admin-page-subtitle">开具与红冲发票</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">申请发票</el-button>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="发票抬头">
          <el-input v-model="query.title" placeholder="发票抬头" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="待开具" value="pending" />
            <el-option label="已开具" value="issued" />
            <el-option label="已红冲" value="red_flushed" />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="invoiceNo" label="发票编号" width="180" />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">
            {{ row.type === 'enterprise' ? '企业' : '个人' }}
          </template>
        </el-table-column>
        <el-table-column prop="title" label="发票抬头" />
        <el-table-column prop="taxNo" label="税号" />
        <el-table-column prop="amount" label="金额">
          <template #default="{ row }">
            ¥{{ row.amount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="issuedAt" label="开具时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.issuedAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === 'pending'" type="primary" link @click="handleIssue(row)">开具</el-button>
            <el-button v-if="row.status === 'issued'" type="danger" link @click="handleRedFlush(row)">红冲</el-button>
          </template>
        </el-table-column>
      </el-table>

      <app-pagination
        v-model:page="query.page"
        v-model:page-size="query.pageSize"
        :total="total"
        @change="loadData"
      />
    </el-card>

    <el-dialog v-model="dialogVisible" title="申请发票" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="发票类型" prop="type">
          <el-radio-group v-model="form.type">
            <el-radio label="personal">个人</el-radio>
            <el-radio label="enterprise">企业</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="发票抬头" prop="title">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="税号">
          <el-input v-model="form.taxNo" />
        </el-form-item>
        <el-form-item label="金额" prop="amount">
          <el-input-number v-model="form.amount" :min="0.01" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="订单号">
          <el-input v-model="form.orderNo" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { invoiceApi } from '@/api/payment'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const submitting = ref(false)
const tableData = ref([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  title: '',
  status: '',
})

const dialogVisible = ref(false)
const formRef = ref()
const form = reactive({
  type: 'personal',
  title: '',
  taxNo: '',
  amount: 0,
  email: '',
  orderNo: '',
})

const rules = {
  type: [{ required: true, message: '请选择发票类型', trigger: 'change' }],
  title: [{ required: true, message: '请输入发票抬头', trigger: 'blur' }],
  amount: [{ required: true, message: '请输入金额', trigger: 'blur' }],
}

function statusType(status) {
  const map = {
    pending: 'info',
    issued: 'success',
    red_flushed: 'danger',
  }
  return map[status] || 'info'
}

function statusText(status) {
  const map = {
    pending: '待开具',
    issued: '已开具',
    red_flushed: '已红冲',
  }
  return map[status] || status
}

function formatDate(date) {
  return date ? new Date(date).toLocaleString() : '-'
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
  query.title = ''
  query.status = ''
  query.page = 1
  loadData()
}

async function loadData() {
  loading.value = true
  try {
    const params = {
      page: query.page,
      page_size: query.pageSize,
      title: query.title,
      status: query.status,
    }
    const res = await invoiceApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openDialog() {
  form.type = 'personal'
  form.title = ''
  form.taxNo = ''
  form.amount = 0
  form.email = ''
  form.orderNo = ''
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    await invoiceApi.create({
      type: form.type,
      title: form.title,
      taxNo: form.taxNo,
      amount: form.amount,
      email: form.email,
      orderNo: form.orderNo,
    })
    ElMessage.success('发票申请已提交')
    dialogVisible.value = false
    loadData()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

async function handleIssue(row) {
  await invoiceApi.issue(row.id)
  ElMessage.success('发票开具成功')
  loadData()
}

async function handleRedFlush(row) {
  await invoiceApi.redFlush(row.id)
  ElMessage.success('发票已红冲')
  loadData()
}

onMounted(loadData)
</script>

<style scoped>
.admin-page {
  padding: 0;
}

.admin-page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.admin-page-title {
  font-size: 24px;
  color: #1e293b;
  margin-bottom: 8px;
}

.admin-page-subtitle {
  color: #64748b;
  font-size: 14px;
}
</style>
