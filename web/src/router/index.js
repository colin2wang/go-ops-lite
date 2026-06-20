import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue')
  },
  {
    path: '/',
    name: 'Layout',
    component: () => import('../views/Layout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('../views/Dashboard.vue'),
        meta: { title: '系统监控', icon: 'Monitor' }
      },
      {
        path: 'deploy',
        name: 'Deploy',
        component: () => import('../views/Deploy.vue'),
        meta: { title: '部署管理', icon: 'Upload' }
      },
      {
        path: 'dsl',
        name: 'DSL',
        component: () => import('../views/DSL.vue'),
        meta: { title: 'DSL 配置', icon: 'Document' }
      },
      {
        path: 'scheduler',
        name: 'Scheduler',
        component: () => import('../views/Scheduler.vue'),
        meta: { title: '定时任务', icon: 'Timer' }
      },
      {
        path: 'system',
        name: 'System',
        component: () => import('../views/System.vue'),
        meta: { title: '环境检测', icon: 'Setting' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  if (to.path !== '/login' && !token) {
    next('/login')
  } else {
    next()
  }
})

export default router
