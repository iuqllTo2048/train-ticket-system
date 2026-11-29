import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  scrollBehavior(to, from, saved) {
    if (saved) return saved
    if (to.path !== from.path) return { top: 0 }
  },
  routes: [
    { path: '/', name: 'home', component: () => import('../views/HomeView.vue'), meta: { title: '车票预订' } },
    { path: '/trains', name: 'trains', component: () => import('../views/TrainsView.vue'), meta: { title: '车次查询' } },
    { path: '/booking/:trainId', name: 'booking', component: () => import('../views/BookingView.vue'), meta: { title: '确认购票' } },
    { path: '/orders', name: 'orders', component: () => import('../views/OrdersView.vue'), meta: { title: '我的订单' } },
    { path: '/orders/:orderNo', name: 'order', component: () => import('../views/OrderDetailView.vue'), meta: { title: '订单详情' } },
    { path: '/admin/trains', name: 'admin', component: () => import('../views/AdminTrainsView.vue'), meta: { title: '车次管理' } },
    { path: '/lab/:panel(runtime|tasks|trie|heap|bitmap)?', name: 'lab', component: () => import('../views/LabView.vue'), meta: { title: '数据化可视化平台' } },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('../views/NotFoundView.vue'), meta: { title: '页面未找到' } },
  ],
})

router.afterEach(to => { document.title = `${to.meta.title ?? '车票预订'} · 行远铁路` })
export default router
