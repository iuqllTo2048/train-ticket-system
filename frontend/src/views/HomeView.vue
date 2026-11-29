<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight, FlaskConical, MapPin, Ticket, TrainFront } from 'lucide-vue-next'
import RouteSearch from '../components/booking/RouteSearch.vue'
import StatusPanel from '../components/common/StatusPanel.vue'
import { useRequest } from '../composables/useRequest'
import { listTrains } from '../api/train'
import { money } from '../format'
import type { RouteQuery } from '../types/api'

const router = useRouter()
const from = ref('')
const to = ref('')
const { data, loading, error, load } = useRequest(signal => listTrains({}, signal))

const routes = computed(() => {
  const grouped = new Map<string, { from: string; to: string; count: number; fare?: number }>()
  for (const train of data.value ?? []) {
    const key = JSON.stringify([train.from_station, train.to_station])
    const route = grouped.get(key) ?? { from: train.from_station, to: train.to_station, count: 0 }
    if (train.available_seats > 0) {
      route.count++
      route.fare = Math.min(route.fare ?? train.price_cents, train.price_cents)
    }
    grouped.set(key, route)
  }
  return [...grouped.values()].slice(0, 3)
})

function search(query: RouteQuery) { void router.push({ name: 'trains', query: { ...query } }) }
onMounted(() => void load())
</script>

<template>
  <section class="home-hero" aria-labelledby="hero-title">
    <div class="container hero-inner">
      <p class="hero-label"><span aria-hidden="true"></span> 行远铁路 · 课程设计演示</p>
      <h1 id="hero-title">下一站，出发。</h1>
      <p class="hero-copy">查询车次、查看余票，预订你的铁路行程。</p>
    </div>
  </section>

  <div class="container home-content">
    <section class="home-search-card surface" aria-labelledby="search-title">
      <div class="home-search-heading"><TrainFront :size="22" /><h2 id="search-title">车票查询</h2></div>
      <RouteSearch v-model:from="from" v-model:to="to" required @search="search" />
    </section>

    <section class="home-routes" aria-labelledby="routes-title">
      <div class="section-heading">
        <div><h2 id="routes-title">可查询线路</h2><p>查看当前铁路服务中的车次和余票。</p></div>
        <RouterLink class="text-link" to="/trains">全部车次 <ArrowRight :size="17" /></RouterLink>
      </div>
      <StatusPanel :loading="loading" :error="error" :empty="!routes.length ? '暂无可查询线路。' : undefined" @retry="load()">
        <div class="route-cards">
          <RouterLink v-for="route in routes" :key="JSON.stringify([route.from, route.to])" class="route-card surface"
            :to="{ name: 'trains', query: { from: route.from, to: route.to } }">
            <span class="square-icon"><MapPin :size="21" /></span>
            <div class="route-card-body"><strong>{{ route.from }} <ArrowRight :size="16" /> {{ route.to }}</strong>
              <small>{{ route.count ? `${route.count} 趟可订` : '暂无可订车次' }}</small>
            </div>
            <span v-if="route.fare !== undefined" class="route-card-fare">{{ money(route.fare) }}<small>起</small></span>
          </RouterLink>
        </div>
      </StatusPanel>
    </section>

    <div class="home-shortcuts">
      <RouterLink class="shortcut surface" to="/orders">
        <span class="square-icon"><Ticket :size="22" /></span><span><strong>我的订单</strong><small>查看已购车票和座位编号</small></span><ArrowRight :size="20" />
      </RouterLink>
      <RouterLink class="shortcut surface" to="/lab">
        <span class="square-icon"><FlaskConical :size="22" /></span><span><strong>数据化可视化平台</strong><small>观察队列、任务与算法运行过程</small></span><ArrowRight :size="20" />
      </RouterLink>
    </div>
  </div>
</template>
