<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">对账管理</h2>
        <p class="admin-page-subtitle">按渠道与日期生成对账单</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">生成对账单</el-button>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="待对账" value="pending" />
            <el-option label="已完成" value="completed" />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="channelName" label="渠道" />
        <el-table-column prop="reconcileDate" label="对账日期" />
        <el-table-column prop="totalCount" label="交易笔数" />
        <el-table-column prop="totalAmount" label="交易金额">
          <template #default="{ row }">
            ¥{{ row.totalAmount?.toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="matchedCount" label="匹配笔数" />
        <el-table-column prop="unmatchedCount" label="未匹配笔数" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 'completed' ? 'success' : 'info'">
              {{ row.status === 'completed' ? '已完成' : '待对账' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleDownload(row)">下载</el-button>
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

    <el-dialog v-model="dialogVisible" title="生成对账单" width="450px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="支付渠道" prop="channelId">
          <el-select v-model="form.channelId" placeholder="请选择" style="width: 100%">
            <el-option
              v-for="ch in channelList"
              :key="ch.id"
              :label="ch.name"
              :value="ch.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="对账日期" prop="reconcileDate">
          <el-date-picker v-model="form.reconcileDate" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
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
import { reconciliationApi, channelApi } from '@/api/payment'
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
  status: '',
})

const dialogVisible = ref(false)
const formRef = ref()
const form = reactive({
  channelId: undefined,
  reconcileDate: '',
})

const rules = {
  channelId: [{ required: true, message: '请选择渠道', trigger: 'change' }],
  reconcileDate: [{ required: true, message: '请选择日期', trigger: 'change' }],
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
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
      status: query.status,
    }
    const res = await reconciliationApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function loadChannels() {
  const res = await channelApi.list({ page: 1, page_size: 999 })
  channelList.value = res.list || []
}

function openDialog() {
  form.channelId = undefined
  form.reconcileDate = ''
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    await reconciliationApi.create({
      channelId: form.channelId,
      reconcileDate: form.reconcileDate,
    })
    ElMessage.success('对账单生成成功')
    dialogVisible.value = false
    loadData()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

async function handleDownload(row) {
  const res = await reconciliationApi.download(row.id)
  const blob = new Blob([res], { type: 'text/csv' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `reconciliation_${row.reconcileDate}.csv`
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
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
