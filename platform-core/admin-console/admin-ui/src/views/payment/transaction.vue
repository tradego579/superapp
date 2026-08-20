<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">交易流水</h2>
        <p class="admin-page-subtitle">查询与管理支付交易记录</p>
      </div>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="交易单号">
          <el-input v-model="query.transactionNo" placeholder="交易单号" clearable />
        </el-form-item>
        <el-form-item label="订单号">
          <el-input v-model="query.orderNo" placeholder="订单号" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="待支付" value="pending" />
            <el-option label="支付成功" value="success" />
            <el-option label="支付失败" value="failed" />
            <el-option label="已退款" value="refunded" />
          </el-select>
        </el-form-item>
        <el-form-item label="渠道">
          <el-select v-model="query.channelId" placeholder="全部" clearable style="width: 160px">
            <el-option
              v-for="ch in channelList"
              :key="ch.id"
              :label="ch.name"
              :value="ch.id"
            />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="transactionNo" label="交易单号" width="180" />
        <el-table-column prop="orderNo" label="订单号" />
        <el-table-column prop="channelName" label="支付渠道" />
        <el-table-column prop="paymentMethod" label="支付方式" />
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
        <el-table-column prop="paidAt" label="支付时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.paidAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status === 'pending'" type="primary" link @click="handleSimulatePay(row)">模拟支付</el-button>
            <el-button v-if="row.status === 'success'" type="warning" link @click="openRefundDialog(row)">退款</el-button>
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

    <el-dialog v-model="refundVisible" title="申请退款" width="400px">
      <el-form :model="refundForm" :rules="refundRules" ref="refundRef" label-width="80px">
        <el-form-item label="交易单号">
          <span>{{ refundForm.transactionNo }}</span>
        </el-form-item>
        <el-form-item label="退款金额" prop="amount">
          <el-input-number v-model="refundForm.amount" :min="0.01" :precision="2" style="width: 100%" />
        </el-form-item>
        <el-form-item label="退款原因">
          <el-input v-model="refundForm.reason" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="refundVisible = false">取消</el-button>
        <el-button type="primary" @click="handleRefund" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { transactionApi, channelApi } from '@/api/payment'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const submitting = ref(false)
const tableData = ref([])
const total = ref(0)
const channelList = ref([])

const query = reactive({
  page: 1,
  pageSize: 10,
  transactionNo: '',
  orderNo: '',
  status: '',
  channelId: undefined,
})

const refundVisible = ref(false)
const refundRef = ref()
const refundForm = reactive({
  transactionNo: '',
  amount: 0,
  reason: '',
})

const refundRules = {
  amount: [{ required: true, message: '请输入退款金额', trigger: 'blur' }],
}

function statusType(status) {
  const map = {
    pending: 'info',
    success: 'success',
    failed: 'danger',
    refunded: 'warning',
  }
  return map[status] || 'info'
}

function statusText(status) {
  const map = {
    pending: '待支付',
    success: '成功',
    failed: '失败',
    refunded: '已退款',
  }
  return map[status] || status
}

function formatDate(date) {
  return date ? new Date(date).toLocaleString() : '-'
}

async function loadChannels() {
  const res = await channelApi.list({ page: 1, page_size: 999 })
  channelList.value = res.list || []
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
  query.transactionNo = ''
  query.orderNo = ''
  query.status = ''
  query.channelId = undefined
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
      orderNo: query.orderNo,
      status: query.status,
    }
    if (query.channelId !== undefined && query.channelId !== '') {
      params.channelId = query.channelId
    }
    const res = await transactionApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

function openRefundDialog(row) {
  refundForm.transactionNo = row.transactionNo
  refundForm.amount = row.amount
  refundForm.reason = ''
  refundVisible.value = true
}

async function handleRefund() {
  try {
    await refundRef.value.validate()
    submitting.value = true
    await transactionApi.refund(refundForm.transactionNo, {
      amount: refundForm.amount,
      reason: refundForm.reason,
    })
    ElMessage.success('退款申请已提交')
    refundVisible.value = false
    loadData()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

async function handleSimulatePay(row) {
  await transactionApi.simulatePay(row.transactionNo)
  ElMessage.success('模拟支付成功')
  loadData()
}

onMounted(() => {
  loadData()
  loadChannels()
})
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
