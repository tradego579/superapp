<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">商品限额</h2>
        <p class="admin-page-subtitle">
          零售日总量 / 用户日额度 / 赠券数。数据在商城库，本页经 Gateway 调用 mall-api。
        </p>
      </div>
    </div>

    <el-alert
      v-if="!gatewayReady"
      type="warning"
      :closable="false"
      show-icon
      title="请确保 Gateway(:8080) 与 mall-api(:8010) 已启动，并已登录平台管理后台获取可用 JWT；或直接使用平台 admin-ui「证件照业务 → 商品限额」。"
      class="mb16"
    />

    <el-card class="mb16">
      <template #header>
        <div class="row-between">
          <span>全局配置</span>
          <el-button type="primary" size="small" :loading="cfgSaving" @click="saveConfig">保存</el-button>
        </div>
      </template>
      <el-form :inline="true">
        <el-form-item label="用户日额度(元)">
          <el-input-number v-model="config.user_daily_quota_yuan" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="默认赠券数">
          <el-input-number v-model="config.default_coupon_grant_qty" :min="0" :max="99" />
        </el-form-item>
      </el-form>
    </el-card>

    <el-card>
      <div class="toolbar">
        <el-input v-model="query.keyword" placeholder="商品标题" clearable style="width: 220px" />
        <el-button type="primary" @click="load">查询</el-button>
      </div>
      <el-table :data="list" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="title" label="商品" min-width="160" />
        <el-table-column prop="daily_stock_limit" label="日总量" width="90" />
        <el-table-column prop="coupon_grant_qty" label="赠券数" width="90" />
        <el-table-column prop="wholesale_price" label="批发价" width="100" />
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-button type="primary" link @click="openEdit(row)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="visible" title="编辑限额" width="420px">
      <el-form label-width="100px">
        <el-form-item label="日总量">
          <el-input-number v-model="form.daily_stock_limit" :min="0" />
        </el-form-item>
        <el-form-item label="赠券数">
          <el-input-number v-model="form.coupon_grant_qty" :min="0" />
        </el-form-item>
        <el-form-item label="批发价">
          <el-input-number v-model="form.wholesale_price" :min="0" :precision="2" />
        </el-form-item>
        <el-form-item label="参与零售">
          <el-switch v-model="form.is_retail" :active-value="1" :inactive-value="0" />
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
import { reactive, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { mmApi } from '@/api/mm'

const loading = ref(false)
const saving = ref(false)
const cfgSaving = ref(false)
const gatewayReady = ref(true)
const list = ref([])
const query = reactive({ keyword: '', page: 1, page_size: 20 })
const config = reactive({ user_daily_quota_yuan: 0, default_coupon_grant_qty: 2 })
const visible = ref(false)
const form = reactive({
  id: 0,
  daily_stock_limit: 0,
  coupon_grant_qty: 2,
  wholesale_price: 0,
  is_retail: 1,
})

async function loadConfig() {
  try {
    const res = await mmApi.getConfig()
    config.user_daily_quota_yuan = Number(res?.user_daily_quota_yuan || 0)
    config.default_coupon_grant_qty = Number(res?.default_coupon_grant_qty ?? 2)
    gatewayReady.value = true
  } catch {
    gatewayReady.value = false
  }
}

async function saveConfig() {
  cfgSaving.value = true
  try {
    await mmApi.updateConfig({ ...config })
    ElMessage.success('已保存')
  } finally {
    cfgSaving.value = false
  }
}

async function load() {
  loading.value = true
  try {
    const res = await mmApi.listProducts(query)
    list.value = res?.list || []
    gatewayReady.value = true
  } catch {
    gatewayReady.value = false
    list.value = []
  } finally {
    loading.value = false
  }
}

function openEdit(row) {
  Object.assign(form, {
    id: row.id,
    daily_stock_limit: row.daily_stock_limit ?? 0,
    coupon_grant_qty: row.coupon_grant_qty ?? 2,
    wholesale_price: Number(row.wholesale_price || 0),
    is_retail: row.is_retail ?? 1,
  })
  visible.value = true
}

async function save() {
  saving.value = true
  try {
    await mmApi.updateProduct(form.id, {
      daily_stock_limit: form.daily_stock_limit,
      coupon_grant_qty: form.coupon_grant_qty,
      wholesale_price: form.wholesale_price,
      is_retail: form.is_retail,
    })
    ElMessage.success('已保存')
    visible.value = false
    load()
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await loadConfig()
  await load()
})
</script>

<style scoped>
.mb16 { margin-bottom: 16px; }
.row-between { display: flex; justify-content: space-between; align-items: center; }
.toolbar { display: flex; gap: 8px; margin-bottom: 12px; }
</style>
