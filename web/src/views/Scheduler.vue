<template>
  <div class="scheduler">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>定时任务管理</span>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon> 新建任务
          </el-button>
        </div>
      </template>

      <el-table :data="tasks" stripe style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" label="任务名称" />
        <el-table-column prop="cron_expr" label="Cron 表达式" width="150" />
        <el-table-column prop="type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTag(row.type)">{{ getTypeName(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-switch v-model="row.enabled" @change="handleToggle(row)" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleRun(row)">立即执行</el-button>
            <el-button type="warning" link @click="showEditDialog(row)">编辑</el-button>
            <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑任务' : '新建任务'" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item label="任务名称">
          <el-input v-model="form.name" placeholder="任务名称" />
        </el-form-item>
        <el-form-item label="Cron 表达式">
          <el-input v-model="form.cron_expr" placeholder="*/5 * * * * *" />
          <div class="cron-tip">
            <el-text type="info" size="small">
              格式：秒 分 时 日 月 周（例如：0 0 2 * * * 表示每天凌晨2点）
            </el-text>
          </div>
        </el-form-item>
        <el-form-item label="任务类型">
          <el-select v-model="form.type" placeholder="选择类型">
            <el-option label="重启服务" value="restart" />
            <el-option label="备份" value="backup" />
            <el-option label="执行 DSL" value="deploy" />
          </el-select>
        </el-form-item>
        <el-form-item label="配置 (JSON)">
          <el-input v-model="form.config" type="textarea" :rows="4" placeholder='{"service": "nginx"}' />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'

const tasks = ref([])
const dialogVisible = ref(false)
const isEdit = ref(false)
const saving = ref(false)
const currentId = ref(null)

const form = ref({
  name: '',
  cron_expr: '',
  type: 'restart',
  config: '{}',
  enabled: true
})

const loadTasks = async () => {
  try {
    tasks.value = await api.get('/scheduler/list') || []
  } catch (e) {}
}

const showCreateDialog = () => {
  isEdit.value = false
  currentId.value = null
  form.value = {
    name: '',
    cron_expr: '',
    type: 'restart',
    config: '{}',
    enabled: true
  }
  dialogVisible.value = true
}

const showEditDialog = (task) => {
  isEdit.value = true
  currentId.value = task.id
  form.value = {
    name: task.name,
    cron_expr: task.cron_expr,
    type: task.type,
    config: task.config || '{}',
    enabled: task.enabled
  }
  dialogVisible.value = true
}

const handleSave = async () => {
  if (!form.value.name || !form.value.cron_expr) {
    ElMessage.warning('请填写必要字段')
    return
  }

  saving.value = true
  try {
    if (isEdit.value) {
      await api.put(`/scheduler/${currentId.value}`, form.value)
    } else {
      await api.post('/scheduler/create', form.value)
    }
    ElMessage.success('保存成功')
    dialogVisible.value = false
    loadTasks()
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const handleDelete = async (task) => {
  try {
    await ElMessageBox.confirm(`确定要删除任务 "${task.name}" 吗？`, '确认删除', {
      type: 'warning'
    })
    await api.delete(`/scheduler/${task.id}`)
    ElMessage.success('删除成功')
    loadTasks()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}

const handleRun = async (task) => {
  try {
    await api.post(`/scheduler/${task.id}/run`)
    ElMessage.success('任务已触发')
  } catch (e) {
    ElMessage.error('触发失败')
  }
}

const handleToggle = async (task) => {
  try {
    await api.put(`/scheduler/${task.id}`, {
      ...task,
      enabled: task.enabled
    })
    ElMessage.success(task.enabled ? '已启用' : '已禁用')
  } catch (e) {
    task.enabled = !task.enabled
    ElMessage.error('操作失败')
  }
}

const getTypeTag = (type) => {
  const map = { restart: 'warning', backup: 'success', deploy: 'primary' }
  return map[type] || 'info'
}

const getTypeName = (type) => {
  const map = { restart: '重启服务', backup: '备份', deploy: '执行DSL' }
  return map[type] || type
}

onMounted(() => {
  loadTasks()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.cron-tip {
  margin-top: 4px;
}
</style>
