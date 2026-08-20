<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">退款管理</h2>
        <p class="admin-page-subtitle">审核与执行退款</p>
      </div>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="交易单号">
          <el-input v-model="query.transactionNo" placeholder="交易单号" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="待审核" value="pending" />
            <el-option label="已审核" value="approved" />
            <el-option label="已驳回" value="rejected" />
            <el-option label="退款成功" value="success" />
            <el-option label="退款失败" value="failed" />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="refundNo" label="退款单号" width="180" />
        <el-table-column prop="transactionNo" label="交易单号" width="180" />
        <el-table-column prop="orderNo" label="订单号" />
        <el-table-column prop="amount" label="退款金额">
          <template #default="{ row }">
            ¥{{ row.amount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="reason" label="退款原因" show-overflow-tooltip />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="申请时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === 'pending'" type="primary" link @click="handleApprove(row)">审核通过</el-button>
            <el-button v-if="row.status === 'pending'" type="danger" link @click="handleReject(row)">驳回</el-button>
            <el-button v-if="row.status === 'approved'" type="success" link @click="handleExecute(row)">执行退款</el-button>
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
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { refundApi } from '@/api/payment'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const tableData = ref([])
const total = ref(0)

const query = reactive({
  page: 1,
  pageSize: 10,
  transactionNo: '',
  status: '',
})

function statusType(status) {
  const map = {
    pending: 'info',
    approved: 'warning',
    rejected: 'danger',
    success: 'success',
    failed: 'danger',
  }
  return map[status] || 'info'
}

function statusText(status) {
  const map = {
    pending: '待审核',
    approved: '已审核',
    rejected: '已驳回',
    success: '成功',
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
  query.transactionNo = ''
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
      transactionNo: query.transactionNo,
      status: query.status,
    }
    const res = await refundApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function handleApprove(row) {
  await refundApi.approve(row.id)
  ElMessage.success('审核通过')
  loadData()
}

async function handleReject(row) {
  await refundApi.reject(row.id)
  ElMessage.success('已驳回')
  loadData()
}

async function handleExecute(row) {
  await refundApi.execute(row.id)
  ElMessage.success('退款执行成功')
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
