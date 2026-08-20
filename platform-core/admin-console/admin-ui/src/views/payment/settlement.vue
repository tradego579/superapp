<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">结算管理</h2>
        <p class="admin-page-subtitle">生成结算批次并执行结算</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">生成结算</el-button>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="批次号">
          <el-input v-model="query.batchNo" placeholder="批次号" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="待处理" value="pending" />
            <el-option label="处理中" value="processing" />
            <el-option label="已完成" value="completed" />
            <el-option label="失败" value="failed" />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="batchNo" label="批次号" width="180" />
        <el-table-column prop="totalCount" label="交易笔数" />
        <el-table-column prop="totalAmount" label="结算金额">
          <template #default="{ row }">
            ¥{{ row.totalAmount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="settledAt" label="结算时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.settledAt) }}
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="openDetails(row)">明细</el-button>
            <el-button v-if="row.status === 'pending'" type="success" link @click="handleExecute(row)">执行结算</el-button>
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

    <el-dialog v-model="dialogVisible" title="生成结算批次" width="450px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="开始日期" prop="startDate">
          <el-date-picker v-model="form.startDate" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
        </el-form-item>
        <el-form-item label="结束日期" prop="endDate">
          <el-date-picker v-model="form.endDate" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="detailsVisible" title="结算明细" width="800px">
      <el-table :data="detailData" border>
        <el-table-column prop="transactionNo" label="交易单号" />
        <el-table-column prop="merchantId" label="商户ID" />
        <el-table-column prop="amount" label="金额">
          <template #default="{ row }">
            ¥{{ row.amount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="fee" label="手续费">
          <template #default="{ row }">
            ¥{{ row.fee?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="tax" label="税费">
          <template #default="{ row }">
            ¥{{ row.tax?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" />
      </el-table>
      <template #footer>
        <el-button @click="detailsVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import { settlementApi } from '@/api/payment'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const submitting = ref(false)
const tableData = ref([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  batchNo: '',
  status: '',
})

const dialogVisible = ref(false)
const formRef = ref()
const form = reactive({
  startDate: '',
  endDate: '',
})

const rules = {
  startDate: [{ required: true, message: '请选择开始日期', trigger: 'change' }],
  endDate: [{ required: true, message: '请选择结束日期', trigger: 'change' }],
}

const detailsVisible = ref(false)
const detailData = ref([])

function statusType(status) {
  const map = {
    pending: 'info',
    processing: 'warning',
    completed: 'success',
    failed: 'danger',
  }
  return map[status] || 'info'
}

function statusText(status) {
  const map = {
    pending: '待处理',
    processing: '处理中',
    completed: '已完成',
    failed: '失败',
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
  query.batchNo = ''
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
      batchNo: query.batchNo,
      status: query.status,
    }
    const res = await settlementApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openDialog() {
  form.startDate = ''
  form.endDate = ''
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    await settlementApi.create({
      startDate: form.startDate,
      endDate: form.endDate,
    })
    ElMessage.success('结算批次生成成功')
    dialogVisible.value = false
    loadData()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

async function handleExecute(row) {
  await settlementApi.execute(row.id)
  ElMessage.success('结算执行成功')
  loadData()
}

async function openDetails(row) {
  const res = await settlementApi.details(row.id)
  detailData.value = res.details || []
  detailsVisible.value = true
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
