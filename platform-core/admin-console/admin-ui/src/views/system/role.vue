<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">角色管理</h2>
        <p class="admin-page-subtitle">管理系统角色与权限分配</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新增角色</el-button>
    </div>

    <el-card>
      <app-search-form :model="query" @search="handleSearch" @reset="handleReset">
        <el-form-item label="关键词">
          <el-input v-model="query.keyword" placeholder="角色名称/编码" clearable />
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
        <el-table-column prop="name" label="角色名称" />
        <el-table-column prop="code" label="角色编码" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="memo" label="备注" />
        <el-table-column label="操作" width="380" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link :icon="Edit" @click="openDialog(row)">编辑</el-button>
            <el-button type="primary" link :icon="Menu" @click="openMenuDialog(row)">分配菜单</el-button>
            <el-button type="primary" link :icon="Lock" @click="openPermissionDialog(row)">分配权限</el-button>
            <el-button type="primary" link :icon="Grid" @click="openAppDialog(row)">分配应用</el-button>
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
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑角色' : '新增角色'" width="500px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="80px">
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="角色编码" prop="code">
          <el-input v-model="form.code" :disabled="isEdit" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.memo" type="textarea" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 分配菜单弹窗 -->
    <el-dialog v-model="menuDialogVisible" title="分配菜单" width="500px">
      <el-tree
        ref="menuTreeRef"
        :data="menuTreeData"
        node-key="id"
        :props="{ label: 'title', children: 'children' }"
        show-checkbox
        default-expand-all
      />
      <template #footer>
        <el-button @click="menuDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAssignMenus" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <!-- 分配权限弹窗 -->
    <el-dialog v-model="permissionDialogVisible" title="分配权限" width="600px">
      <el-tree
        ref="permissionTreeRef"
        :data="permissionTreeData"
        node-key="id"
        :props="{ label: 'name', children: 'children' }"
        show-checkbox
        default-expand-all
      />
      <template #footer>
        <el-button @click="permissionDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleAssignPermissions" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="appDialogVisible" title="分配可管理 App" width="480px">
      <p class="app-hint">勾选该角色登录后能在顶部切换器看到的 App。「全部」表示不限。</p>
      <el-checkbox v-model="appAll" @change="onAppAllChange">全部 App（*）</el-checkbox>
      <el-checkbox-group v-model="appChecked" :disabled="appAll" class="app-checks">
        <el-checkbox v-for="a in appOptions" :key="a.id" :label="a.id">{{ a.name }}（{{ a.id }}）</el-checkbox>
      </el-checkbox-group>
      <template #footer>
        <el-button @click="appDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleAssignApps">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Delete, Menu, Lock, Grid } from '@element-plus/icons-vue'
import { roleApi, menuApi, permissionApi } from '@/api/system'
import { appsApi } from '@/api/apps'
import AppSearchForm from '@/components/AppSearchForm.vue'
import AppPagination from '@/components/AppPagination.vue'

const loading = ref(false)
const submitting = ref(false)
const tableData = ref([])
const total = ref(0)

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
  name: '',
  code: '',
  sort: 0,
  status: 1,
  memo: '',
})

const rules = {
  name: [{ required: true, message: '请输入角色名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入角色编码', trigger: 'blur' }],
}

const menuDialogVisible = ref(false)
const menuTreeRef = ref()
const menuTreeData = ref([])
const currentRoleId = ref(null)

const permissionDialogVisible = ref(false)
const permissionTreeRef = ref()
const permissionTreeData = ref([])

const appDialogVisible = ref(false)
const appOptions = ref([])
const appChecked = ref([])
const appAll = ref(false)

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
    const res = await roleApi.list(params)
    tableData.value = res.list || []
    total.value = res.total || 0
  } finally {
    loading.value = false
  }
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
  form.name = row?.name || ''
  form.code = row?.code || ''
  form.sort = row?.sort ?? 0
  form.status = row?.status ?? 1
  form.memo = row?.memo || ''
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    if (isEdit.value) {
      await roleApi.update(form.id, {
        name: form.name,
        sort: form.sort,
        status: form.status,
        memo: form.memo,
      })
      ElMessage.success('更新成功')
    } else {
      await roleApi.create({
        name: form.name,
        code: form.code,
        sort: form.sort,
        status: form.status,
        memo: form.memo,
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

async function handleDelete(id) {
  await roleApi.delete(id)
  ElMessage.success('删除成功')
  loadData()
}

async function openMenuDialog(row) {
  currentRoleId.value = row.id
  const menus = await menuApi.list()
  menuTreeData.value = buildMenuTree(menus)
  menuDialogVisible.value = true
  await nextTick()
  menuTreeRef.value.setCheckedKeys(row.menuIds || [], false)
}

async function handleAssignMenus() {
  submitting.value = true
  try {
    const checkedKeys = menuTreeRef.value.getCheckedKeys(false)
    const halfCheckedKeys = menuTreeRef.value.getHalfCheckedKeys()
    const menuIds = [...checkedKeys, ...halfCheckedKeys]
    await roleApi.assignMenus(currentRoleId.value, menuIds)
    ElMessage.success('菜单分配成功')
    menuDialogVisible.value = false
    loadData()
  } finally {
    submitting.value = false
  }
}

async function openPermissionDialog(row) {
  currentRoleId.value = row.id
  const res = await permissionApi.list({ page: 1, page_size: 999 })
  permissionTreeData.value = buildPermissionTree(res.list || [])
  permissionDialogVisible.value = true
  await nextTick()
  permissionTreeRef.value.setCheckedKeys(row.permissionIds || [], false)
}

async function handleAssignPermissions() {
  submitting.value = true
  try {
    const checkedKeys = permissionTreeRef.value.getCheckedKeys(false)
    // 过滤掉分组前缀节点，只保留真实权限 ID（数字）
    const permissionIds = checkedKeys.filter((id) => typeof id === 'number')
    await roleApi.assignPermissions(currentRoleId.value, permissionIds)
    ElMessage.success('权限分配成功')
    permissionDialogVisible.value = false
    loadData()
  } finally {
    submitting.value = false
  }
}

async function openAppDialog(row) {
  currentRoleId.value = row.id
  const data = await appsApi.manageList()
  appOptions.value = data?.list || []
  const ids = row.appIds || []
  appAll.value = ids.includes('*')
  appChecked.value = appAll.value ? [] : [...ids]
  appDialogVisible.value = true
}

function onAppAllChange(val) {
  if (val) appChecked.value = []
}

async function handleAssignApps() {
  submitting.value = true
  try {
    const appIds = appAll.value ? ['*'] : appChecked.value
    await roleApi.assignApps(currentRoleId.value, appIds)
    ElMessage.success('应用范围已更新')
    appDialogVisible.value = false
    loadData()
  } finally {
    submitting.value = false
  }
}

function buildMenuTree(menus, parentId = 0) {
  return menus
    .filter((m) => m.parentId === parentId)
    .map((m) => ({
      ...m,
      children: buildMenuTree(menus, m.id),
    }))
}

function buildPermissionTree(permissions) {
  // 按资源前缀分组，方便展示
  const groups = {}
  permissions.forEach((p) => {
    const prefix = p.code.split(':').slice(0, 2).join(':')
    if (!groups[prefix]) {
      groups[prefix] = []
    }
    groups[prefix].push(p)
  })
  return Object.keys(groups).map((prefix) => ({
    id: prefix,
    name: prefix,
    children: groups[prefix].map((p) => ({ id: p.id, name: `${p.name} (${p.code})` })),
  }))
}

onMounted(() => {
  loadData()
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
.app-hint { margin: 0 0 12px; color: #64748b; font-size: 13px; }
.app-checks { display: flex; flex-direction: column; gap: 8px; margin-top: 12px; }
</style>
