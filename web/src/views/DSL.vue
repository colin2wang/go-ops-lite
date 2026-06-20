<template>
  <div class="dsl">
    <el-row :gutter="20">
      <el-col :span="8">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>DSL 配置列表</span>
              <el-button type="primary" size="small" @click="handleNew">
                <el-icon><Plus /></el-icon> 新建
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
            <el-empty v-if="configs.length === 0" description="暂无配置" />
          </div>
        </el-card>
      </el-col>
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>{{ isEditing ? '编辑配置' : '新建配置' }}</span>
              <div>
                <el-button type="primary" @click="handleSave" :loading="saving">
                  <el-icon><Check /></el-icon> 保存
                </el-button>
                <el-button type="success" @click="handleExecute" :disabled="!currentId">
                  <el-icon><VideoPlay /></el-icon> 执行
                </el-button>
              </div>
            </div>
          </template>
          <el-form :model="form" label-width="80px">
            <el-form-item label="名称">
              <el-input v-model="form.name" placeholder="配置名称" />
            </el-form-item>
            <el-form-item label="DSL 内容">
              <el-input
                v-model="form.content"
                type="textarea"
                :autosize="{ minRows: 15, maxRows: 30 }"
                placeholder="在此输入 YAML DSL 配置..."
              />
            </el-form-item>
          </el-form>

          <el-divider>预览模板</el-divider>
          <div class="template-list">
            <el-button size="small" @click="insertTemplate('java')">Java 部署模板</el-button>
            <el-button size="small" @click="insertTemplate('static')">静态资源模板</el-button>
            <el-button size="small" @click="insertTemplate('combined')">组合模板</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { dslApi } from '../api'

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
name: "Java 应用部署"
tasks:
  - name: "部署后端服务"
    type: java_deploy
    config:
      jar_name: "my-app.jar"
      target_path: "/opt/app/my-app.jar"
      start_cmd: "java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar"
      health_check_url: "http://localhost:8080/health"`,
  static: `version: "1.0"
name: "前端资源部署"
tasks:
  - name: "部署前端资源"
    type: static_deploy
    config:
      package_name: "web-dist.zip"
      target_path: "/var/www/html"
      clean_before_extract: true`,
  combined: `version: "1.0"
name: "全量部署"
tasks:
  - name: "更新后端服务"
    type: java_deploy
    config:
      jar_name: "my-app.jar"
      target_path: "/opt/app/my-app.jar"
      start_cmd: "java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar"
      health_check_url: "http://localhost:8080/health"
  - name: "更新前端资源"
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
    ElMessage.warning('请输入配置名称')
    return
  }
  if (!form.value.content) {
    ElMessage.warning('请输入 DSL 内容')
    return
  }

  saving.value = true
  try {
    await dslApi.save({
      id: currentId.value || 0,
      name: form.value.name,
      content: form.value.content
    })
    ElMessage.success('保存成功')
    loadConfigs()
  } catch (e) {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

const handleExecute = async () => {
  if (!currentId.value) {
    ElMessage.warning('请先选择配置')
    return
  }

  try {
    await ElMessageBox.confirm('确定要执行此配置吗？', '确认执行', {
      type: 'warning'
    })
    const res = await dslApi.execute(currentId.value)
    ElMessage.success(`任务已启动，ID: ${res.task_id}`)
  } catch (e) {
    if (e !== 'cancel') {
      ElMessage.error('执行失败')
    }
  }
}

const insertTemplate = (type) => {
  form.value.content = templates[type]
}

const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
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
