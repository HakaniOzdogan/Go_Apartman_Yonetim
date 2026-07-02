import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import LoginView from '../views/LoginView.vue'
import DashboardView from '../views/DashboardView.vue'
import DaireYonetimiView from '../views/DaireYonetimiView.vue'
import AidatlarView from '../views/AidatlarView.vue'
import TaleplerView from '../views/TaleplerView.vue'
import TalepDetayView from '../views/TalepDetayView.vue'
import DuyurularView from '../views/DuyurularView.vue'
import KullaniciYonetimiView from '../views/KullaniciYonetimiView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/login', name: 'login', component: LoginView },
    { path: '/', name: 'dashboard', component: DashboardView, meta: { requiresAuth: true } },
    {
      path: '/daireler',
      name: 'daireler',
      component: DaireYonetimiView,
      meta: { requiresAuth: true, requiresRole: 'yonetici' },
    },
    { path: '/aidatlar', name: 'aidatlar', component: AidatlarView, meta: { requiresAuth: true } },
    { path: '/talepler', name: 'talepler', component: TaleplerView, meta: { requiresAuth: true } },
    {
      path: '/talepler/:id',
      name: 'talep-detay',
      component: TalepDetayView,
      meta: { requiresAuth: true },
      props: true,
    },
    { path: '/duyurular', name: 'duyurular', component: DuyurularView, meta: { requiresAuth: true } },
    {
      path: '/kullanicilar',
      name: 'kullanicilar',
      component: KullaniciYonetimiView,
      meta: { requiresAuth: true, requiresRole: 'yonetici' },
    },
  ],
})

router.beforeEach((to) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth && !authStore.isLoggedIn) {
    return { name: 'login' }
  }

  if (to.name === 'login' && authStore.isLoggedIn) {
    return { name: 'dashboard' }
  }

  if (to.meta.requiresRole && authStore.role !== to.meta.requiresRole) {
    return { name: 'dashboard' }
  }
})

export default router
