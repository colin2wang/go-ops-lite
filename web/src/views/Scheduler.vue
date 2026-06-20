<template>
  <div class="scheduler">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('scheduler.title') }}</span>
          <el-button type="primary" @click="showCreateDialog">
            <el-icon><Plus /></el-icon> {{ t('scheduler.newTask') }}
          </el-button>
        </div>
      </template>

      <el-table :data="tasks" stripe style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="name" :label="t('scheduler.taskName')" />
        <el-table-column prop="cron_expr" :label="t('scheduler.cronExpr')" width="150" />
        <el-table-column prop="type" :label="t('scheduler.taskType')" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTag(row.type)">{{ getTypeName(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="t('scheduler.enabled')" width="100">
          <template #default="{ row }">
            <el-switch v-model="row.enabled" @change="handleToggle(row)" />
          </template>
        </el-table-column>
        <el-table-column :label="t('common.操作')" width="180">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleRun(row)">{{ t('scheduler.runNow') }}</el-button>
            <el-button type="warning" link @click="showEditDialog(row)">{{ t('common.edit') }}</el-button>
            <el-button type="danger" link @click="handleDelete(row)">{{ t('common.delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="dialogVisible" :title="isEdit ? t('common.edit') : t('scheduler.newTask')" width="500px">
      <el-form :model="form" label-width="100px">
        <el-form-item :label="t('scheduler.taskName')">
          <el-input v-model="form.name" :placeholder="t('scheduler.taskName')" />
        </el-form-item>
        <el-form-item :label="t('scheduler.cronExpr')">
          <el-input v-model="form.cron_expr" placeholder="*/5 * * * * *" />
          <div class="cron-tip">
            <el-text type="info" size="small">
              {{ t('scheduler.cronTip') }}
            </el-text>
          </div>
        </el-form-item>
        <el-form-item :label="t('scheduler.taskType')">
          <el-select v-model="form.type">
            <el-option :label="t('scheduler.restartService')" value="restart" />
            <el-option :label="t('scheduler.backup')" value="backup" />
            <el-option :label="t('scheduler.executeDsl')" value="deploy" />
          </el-select>
        </el-form-item>
        <el-form-item :label="t('scheduler.config')">
          <el-input v-model="form.config" type="textarea" :rows="4" placeholder='{"service": "nginx"}' />
        </el-form-item>
        <el-form-item :label="t('scheduler.enabled')">
          <el-switch v-model="form.enabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ t('common.cancel') }}</el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">{{ t('common.save') }}</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'

const { t } = useI18n()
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
    ElMessage.warning(t('dsl.enterName'))
    return
  }

  saving.value = true
  try {
    if (isEdit.value) {
      await api.put(`/scheduler/${currentId.value}`, form.value)
    } else {
      await api.post('/scheduler/create', form.value)
    }
    ElMessage.success(t('common.success'))
    dialogVisible.value = false
    loadTasks()
  } catch (e) {
    ElMessage.error(t('common.error'))
  } finally {
    saving.value = false
  }
}

const handleDelete = async (task) => {
  try {
    await ElMessageBox.confirm(t('scheduler.confirmDelete'), t('common.confirm'), {
      type: 'warning'
    })
    await api.delete(`/scheduler/${task.id}`)
    ElMessage.success(t('scheduler.deleted'))
    loadTasks()
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(t('common.error'))
    }
  }
}

const handleRun = async (task) => {
  try {
    await api.post(`/scheduler/${task.id}/run`)
    ElMessage.success(t('scheduler.taskTriggered'))
  } catch (e) {
    ElMessage.error(t('common.error'))
  }
}

const handleToggle = async (task) => {
  try {
    await api.put(`/scheduler/${task.id}`, {
      ...task,
      enabled: task.enabled
    })
    ElMessage.success(task.enabled ? t('scheduler.enabledMsg') : t('scheduler.disabledMsg'))
  } catch (e) {
    task.enabled = !task.enabled
    ElMessage.error(t('common.error'))
  }
}

const getTypeTag = (type) => {
  const map = { restart: 'warning', backup: 'success', deploy: 'primary' }
  return map[type] || 'info'
}

const getTypeName = (type) => {
  const map = { restart: t('scheduler.restartService'), backup: t('scheduler.backup'), deploy: t('scheduler.executeDsl') }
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
