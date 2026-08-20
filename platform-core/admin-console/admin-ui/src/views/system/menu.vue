<template>
  <div class="admin-page">
    <div class="admin-page-header">
      <div>
        <h2 class="admin-page-title">菜单管理</h2>
        <p class="admin-page-subtitle">管理系统菜单与路由</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="openDialog()">新增菜单</el-button>
    </div>

    <el-card>
      <el-table
        :data="menuTreeData"
        v-loading="loading"
        row-key="id"
        :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
        border
        default-expand-all
      >
        <el-table-column prop="title" label="菜单名称" width="200" />
        <el-table-column prop="name" label="标识" width="150" />
        <el-table-column prop="path" label="路径" />
        <el-table-column prop="component" label="组件" />
        <el-table-column prop="icon" label="图标" width="100" />
        <el-table-column prop="sort" label="排序" width="80" />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.type === 1">目录</el-tag>
            <el-tag v-else-if="row.type === 2" type="success">菜单</el-tag>
            <el-tag v-else type="warning">按钮</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="visible" label="可见" width="80">
          <template #default="{ row }">
            {{ row.visible === 1 ? '是' : '否' }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link :icon="Edit" @click="openDialog(row)">编辑</el-button>
            <el-button type="primary" link :icon="Plus" @click="openDialog(null, row.id)">新增</el-button>
            <el-popconfirm title="确认删除？" @confirm="handleDelete(row.id)">
              <template #reference>
                <el-button type="danger" link :icon="Delete">删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑菜单' : '新增菜单'" width="550px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="上级菜单">
          <el-tree-select
            v-model="form.parentId"
            :data="menuOptions"
            :props="{ label: 'title', value: 'id', children: 'children' }"
            check-strictly
            clearable
            placeholder="请选择上级菜单"
          />
        </el-form-item>
        <el-form-item label="菜单名称" prop="title">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="菜单标识" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="路由路径">
          <el-input v-model="form.path" />
        </el-form-item>
        <el-form-item label="组件路径">
          <el-input v-model="form.component" placeholder="views/system/user.vue" />
        </el-form-item>
        <el-form-item label="图标">
          <el-input v-model="form.icon" />
        </el-form-item>
        <el-form-item label="菜单类型">
          <el-radio-group v-model="form.type">
            <el-radio :label="1">目录</el-radio>
            <el-radio :label="2">菜单</el-radio>
            <el-radio :label="3">按钮</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="权限标识">
          <el-input v-model="form.perms" placeholder="system:user:list" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" />
        </el-form-item>
        <el-form-item label="显示状态">
          <el-radio-group v-model="form.visible">
            <el-radio :label="1">显示</el-radio>
            <el-radio :label="0">隐藏</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="菜单状态">
          <el-radio-group v-model="form.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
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
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'
import { menuApi } from '@/api/system'

const loading = ref(false)
const submitting = ref(false)
const menuList = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const formRef = ref()
const form = reactive({
  id: undefined,
  parentId: 0,
  name: '',
  title: '',
  path: '',
  component: '',
  icon: '',
  type: 1,
  sort: 0,
  visible: 1,
  status: 1,
  perms: '',
})

const rules = {
  title: [{ required: true, message: '请输入菜单名称', trigger: 'blur' }],
  name: [{ required: true, message: '请输入菜单标识', trigger: 'blur' }],
}

const menuTreeData = computed(() => buildMenuTree(menuList.value))
const menuOptions = computed(() => [{ id: 0, title: '顶级菜单', children: menuTreeData.value }])

async function loadData() {
  loading.value = true
  try {
    menuList.value = await menuApi.list()
  } finally {
    loading.value = false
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

function openDialog(row, parentId = 0) {
  isEdit.value = !!row
  form.id = row?.id
  form.parentId = row?.parentId ?? parentId
  form.name = row?.name || ''
  form.title = row?.title || ''
  form.path = row?.path || ''
  form.component = row?.component || ''
  form.icon = row?.icon || ''
  form.type = row?.type ?? 1
  form.sort = row?.sort ?? 0
  form.visible = row?.visible ?? 1
  form.status = row?.status ?? 1
  form.perms = row?.perms || ''
  dialogVisible.value = true
}

async function handleSubmit() {
  try {
    await formRef.value.validate()
    submitting.value = true
    const data = {
      parentId: form.parentId,
      name: form.name,
      title: form.title,
      path: form.path,
      component: form.component,
      icon: form.icon,
      type: form.type,
      sort: form.sort,
      visible: form.visible,
      status: form.status,
      perms: form.perms,
    }
    if (isEdit.value) {
      await menuApi.update(form.id, data)
      ElMessage.success('更新成功')
    } else {
      await menuApi.create(data)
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
  await menuApi.delete(id)
  ElMessage.success('删除成功')
  loadData()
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
</style>
