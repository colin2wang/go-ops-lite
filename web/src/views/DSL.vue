<template>
  <div class="dsl">
    <el-row :gutter="20">
      <el-col :span="8">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>{{ t('dsl.title') }}</span>
              <el-button type="primary" size="small" @click="handleNew">
                <el-icon><Plus /></el-icon> {{ t('dsl.newConfig') }}
              </el-button>
            </div>
          </template>
          <div class="config-list">
            <div
              v-for="item in configs"
              :key="item.id"
              :class="['config-item', { active: currentId === item.id }]"
              @click="selectConfig(item)"
            >
              <div class="config-name">{{ item.name }}</div>
              <div class="config-time">{{ formatDate(item.updated_at) }}</div>
            </div>
            <el-empty v-if="configs.length === 0" :description="t('common.noData')" />
          </div>
        </el-card>
      </el-col>
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>{{ isEditing ? t('dsl.editConfig') : t('dsl.newConfigTitle') }}</span>
              <div>
                <el-button type="primary" @click="handleSave" :loading="saving">
                  <el-icon><Check /></el-icon> {{ t('common.save') }}
                </el-button>
                <el-button type="success" @click="handleExecute" :disabled="!currentId">
                  <el-icon><VideoPlay /></el-icon> {{ t('common.execute') }}
                </el-button>
              </div>
            </div>
          </template>
          <el-form :model="form" label-width="80px">
            <el-form-item :label="t('dsl.configName')">
              <el-input v-model="form.name" :placeholder="t('dsl.configName')" />
            </el-form-item>
            <el-form-item :label="t('dsl.dslContent')">
              <el-input
                v-model="form.content"
                type="textarea"
                :autosize="{ minRows: 15, maxRows: 30 }"
                :placeholder="t('dsl.dslPlaceholder')"
              />
            </el-form-item>
          </el-form>

          <el-divider>{{ t('common.execute') }}</el-divider>
          <div class="template-list">
            <el-button size="small" @click="insertTemplate('java')">{{ t('dsl.javaTemplate') }}</el-button>
            <el-button size="small" @click="insertTemplate('static')">{{ t('dsl.staticTemplate') }}</el-button>
            <el-button size="small" @click="insertTemplate('combined')">{{ t('dsl.combinedTemplate') }}</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox } from 'element-plus'
import { dslApi } from '../api'

const { t } = useI18n()
const configs = ref([])
const currentId = ref(null)
const isEditing = ref(false)
const saving = ref(false)

const form = ref({
  name: '',
  content: ''
})

const templates = {
  java: `version: "1.0"
name: "Java Deploy"
tasks:
  - name: "Deploy backend"
    type: java_deploy
    config:
      jar_name: "my-app.jar"
      target_path: "/opt/app/my-app.jar"
      start_cmd: "java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar"
      health_check_url: "http://localhost:8080/health"`,
  static: `version: "1.0"
name: "Static Deploy"
tasks:
  - name: "Deploy frontend"
    type: static_deploy
    config:
      package_name: "web-dist.zip"
      target_path: "/var/www/html"
      clean_before_extract: true`,
  combined: `version: "1.0"
name: "Full Deploy"
tasks:
  - name: "Deploy backend"
    type: java_deploy
    config:
      jar_name: "my-app.jar"
      target_path: "/opt/app/my-app.jar"
      start_cmd: "java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar"
      health_check_url: "http://localhost:8080/health"
  - name: "Deploy frontend"
    type: static_deploy
    config:
      package_name: "web-dist.zip"
      target_path: "/var/www/html"`
}

const loadConfigs = async () => {
  try {
    configs.value = await dslApi.list() || []
  } catch (e) {}
}

const selectConfig = (item) => {
  currentId.value = item.id
  isEditing.value = true
  form.value.name = item.name
  form.value.content = item.content
}

const handleNew = () => {
  currentId.value = null
  isEditing.value = false
  form.value.name = ''
  form.value.content = ''
}

const handleSave = async () => {
  if (!form.value.name) {
    ElMessage.warning(t('dsl.enterName'))
    return
  }
  if (!form.value.content) {
    ElMessage.warning(t('dsl.enterContent'))
    return
  }

  saving.value = true
  try {
    await dslApi.save({
      id: currentId.value || 0,
      name: form.value.name,
      content: form.value.content
    })
    ElMessage.success(t('dsl.saveSuccess'))
    loadConfigs()
  } catch (e) {
    ElMessage.error(t('dsl.saveFailed'))
  } finally {
    saving.value = false
  }
}

const handleExecute = async () => {
  if (!currentId.value) {
    ElMessage.warning(t('dsl.selectConfig'))
    return
  }

  try {
    await ElMessageBox.confirm(t('dsl.confirmExecute'), t('common.confirm'), {
      type: 'warning'
    })
    const res = await dslApi.execute(currentId.value)
    ElMessage.success(`${t('dsl.taskStarted')} ${res.task_id}`)
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error(t('common.error'))
    }
  }
}

const insertTemplate = (type) => {
  form.value.content = templates[type]
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString()
}

onMounted(() => {
  loadConfigs()
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.config-list {
  max-height: 500px;
  overflow-y: auto;
}

.config-item {
  padding: 12px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.config-item:hover {
  border-color: #409eff;
}

.config-item.active {
  border-color: #409eff;
  background: #ecf5ff;
}

.config-name {
  font-weight: 500;
  margin-bottom: 4px;
}

.config-time {
  font-size: 12px;
  color: #909399;
}

.template-list {
  display: flex;
  gap: 8px;
}
</style>
