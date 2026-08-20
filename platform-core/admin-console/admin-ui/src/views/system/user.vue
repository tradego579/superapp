<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">用户管理</h2>
        <p class="admin-page-subtitle">管理系统管理员账号</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新增用户</el-button>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="用户名/昵称/手机号" clearable />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="query.status" placeholder="全部" clearable>
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
      </app-search-form>

      <el-table :data="tableData" v-loading="loading" border>
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="username" label="用户名" />
        <el-table-column prop="nickname" label="昵称" />
        <el-table-column prop="phone" label="手机号" />
        <el-table-column prop="email" label="邮箱" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-switch
              v-model="row.status"
              :active-value="1"
              :inactive-value="0"
              @change="(val) => handleStatusChange(row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column prop="createdAt" label="创建时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.createdAt) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link :icon="Edit" @click="openDialog(row)">编辑</el-button>
            <el-button type="primary" link :icon="Key" @click="openPasswordDialog(row)">重置密码</el-button>
            <el-button type="primary" link :icon="UserFilled" @click="openRoleDialog(row)">分配角色</el-button>
            <el-popconfirm title="确认删除？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button type="danger" link :icon="Delete">删除</el-button>
              </template>
            </el-popconfirm>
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

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '新增用户'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="密码" prop="password" v-if="!isEdit">
          <el-input v-model="form.password" type="password" show-password />
        </el-form-item>
        <el-form-item label="昵称">
          <el-input v-model="form.nickname" />
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="角色" v-if="isEdit">
          <el-select v-model="form.roleIds" multiple placeholder="选择角色">
            <el-option
              v-for="role in roleList"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 重置密码弹窗 -->
    <el-dialog v-model="passwordDialogVisible" title="重置密码" width="400px">
      <el-form :model="passwordForm" :rules="passwordRules" ref="passwordFormRef" label-width="80px">
        <el-form-item label="新密码" prop="password">
          <el-input v-model="passwordForm.password" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="passwordDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleResetPassword" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 分配角色弹窗 -->
    <el-dialog v-model="roleDialogVisible" title="分配角色" width="400px">
      <el-form label-width="80px">
        <el-form-item label="角色">
          <el-select v-model="selectedRoleIds" multiple placeholder="选择角色" style="width: 100%">
            <el-option
              v-for="role in roleList"
              :key="role.id"
              :label="role.name"
              :value="role.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAssignRoles" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Delete, Key, UserFilled } from '@element-plus/icons-vue'
import { userApi, roleApi } from '@/api/system'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const submitting = ref(false)
const tableData = ref([])
const total = ref(0)
const roleList = ref([])

const query = reactive({
  page: 1,
  pageSize: 10,
  keyword: '',
  status: undefined,
})

const dialogVisible = ref(false)
const isEdit = ref(false)
const formRef = ref()
const form = reactive({
  id: undefined,
  username: '',
  password: '',
  nickname: '',
  phone: '',
  email: '',
  status: 1,
  roleIds: [],
})

const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

const passwordDialogVisible = ref(false)
const passwordFormRef = ref()
const passwordForm = reactive({ id: undefined, password: '' })
const passwordRules = {
  password: [{ required: true, message: '请输入新密码', trigger: 'blur' }],
}

const roleDialogVisible = ref(false)
const currentUserId = ref(null)
const selectedRoleIds = ref([])

function formatDate(date) {
  if (!date) return '-'
  return new Date(date).toLocaleString()
}

async function loadData() {
  loading.value = true
  try {
    const params = {
      page: query.page,
      page_size: query.pageSize,
      keyword: query.keyword,
    }
    if (query.status !== undefined && query.status !== '') {
      params.status = query.status
    }
    const res = await userApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
}

async function loadRoles() {
  const res = await roleApi.list({ page: 1, page_size: 999 })
  roleList.value = res.list || []
}

function handleSearch() {
  query.page = 1
  loadData()
}

function handleReset() {
  query.keyword = ''
  query.status = undefined
  query.page = 1
  loadData()
}

function openDialog(row) {
  isEdit.value = !!row
  form.id = row?.id
  form.username = row?.username || ''
  form.password = ''
  form.nickname = row?.nickname || ''
  form.phone = row?.phone || ''
  form.email = row?.email || ''
  form.status = row?.status ?? 1
  form.roleIds = row?.roles ? [] : []
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    if (isEdit.value) {
      await userApi.update(form.id, {
        nickname: form.nickname,
        phone: form.phone,
        email: form.email,
        status: form.status,
      })
      if (form.roleIds?.length) {
        await userApi.assignRoles(form.id, form.roleIds)
      }
      ElMessage.success('更新成功')
    } else {
      await userApi.create({
        username: form.username,
        password: form.password,
        nickname: form.nickname,
        phone: form.phone,
        email: form.email,
        status: form.status,
      })
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadData()
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

async function handleStatusChange(row, status) {
  try {
    await userApi.updateStatus(row.id, status)
    ElMessage.success('状态更新成功')
  } catch {
    row.status = status === 1 ? 0 : 1
  }
}

async function handleDelete(id) {
  await userApi.delete(id)
  ElMessage.success('删除成功')
  loadData()
}

function openPasswordDialog(row) {
  passwordForm.id = row.id
  passwordForm.password = ''
  passwordDialogVisible.value = true
}

async function handleResetPassword() {
  try {
    await passwordFormRef.value.validate()
    submitting.value = true
    await userApi.resetPassword(passwordForm.id, passwordForm.password)
    ElMessage.success('密码重置成功')
    passwordDialogVisible.value = false
  } catch (error) {
    console.error(error)
  } finally {
    submitting.value = false
  }
}

function openRoleDialog(row) {
  currentUserId.value = row.id
  selectedRoleIds.value = []
  roleDialogVisible.value = true
}

async function handleAssignRoles() {
  submitting.value = true
  try {
    await userApi.assignRoles(currentUserId.value, selectedRoleIds.value)
    ElMessage.success('角色分配成功')
    roleDialogVisible.value = false
    loadData()
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadData()
  loadRoles()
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
