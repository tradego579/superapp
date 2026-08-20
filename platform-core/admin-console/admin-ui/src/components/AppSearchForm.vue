<template>
  <el-form :model="model" inline class="search-form">
    <slot />
    <el-form-item>
      <el-button type="primary" :icon="Search" @click="emit('search')">查询</el-button>
      <el-button :icon="RefreshRight" @click="emit('reset')">重置</el-button>
    </el-form-item>
  </el-form>
</template>

<script setup>
import { Search, RefreshRight } from '@element-plus/icons-vue'

defineProps({
  model: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['search', 'reset'])
</script>

<style scoped>
.search-form {
  margin-bottom: 16px;
}
</style>
