import { createRouter, createWebHashHistory } from 'vue-router'
import SaleView from '../views/SaleView.vue'
import MovementsView from '../views/MovementsView.vue'
import ReturnsView from '../views/ReturnsView.vue'

// Hash history: la app se sirve desde el asset server de Wails, sin servidor web.
export default createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', name: 'venta', component: SaleView },
    { path: '/movimientos', name: 'movimientos', component: MovementsView },
    { path: '/devoluciones', name: 'devoluciones', component: ReturnsView },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
})
