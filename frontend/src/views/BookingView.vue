<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Armchair, ArrowRight, CircleCheck, Clock3, FlaskConical, Minus, Plus, RefreshCw, TrainFront } from 'lucide-vue-next'
import { getTrain } from '../api/train'
import { getBitmap, previewBitmap } from '../api/visualization'
import { useRequest } from '../composables/useRequest'
import { usePurchaseTask } from '../composables/usePurchaseTask'
import { useDemoUser } from '../stores/demoUser'
import { money, taskLabels } from '../format'
import BitmapGrid from '../components/visualization/BitmapGrid.vue'
import StatusPanel from '../components/common/StatusPanel.vue'
import OrderCard from '../components/booking/OrderCard.vue'
import type { BitmapState } from '../types/api'

const route = useRoute()
const id = String(route.params.trainId)
const user = useDemoUser()
const quantity = ref(1)
const previous = ref<BitmapState>()
const { data: train, loading: trainLoading, error: trainError, load: loadTrain } = useRequest(signal => getTrain(id, signal))
const { data: seat, loading: seatLoading, error: seatError, load: loadSeat } = useRequest(signal => getBitmap(id, signal))
const { data: preview, loading: previewLoading, error: previewError, load: loadPreview, clear: clearPreview } = useRequest(signal => previewBitmap(id, quantity.value, signal))
const maxQuantity = computed(() => Math.min(train.value?.available_seats ?? 0, 10))
const validQuantity = computed(() => Number.isInteger(quantity.value) && quantity.value >= 1 && quantity.value <= maxQuantity.value)
const { phase, taskId, task, order, error, restore, submit, resume, stopWaiting, startAnother } = usePurchaseTask(id, refreshAfterOrder)
const locked = computed(() => !['idle', 'failed'].includes(phase.value))

function refreshSeats() {
  clearPreview()
  previous.value = seat.value?.bitmap
  void loadSeat()
}
function refreshAfterOrder() {
  refreshSeats()
  void loadTrain()
}
function resetUnknown() {
  if (window.confirm('确认你已查看该演示用户的订单，并愿意发起一笔新的购票请求？')) startAnother()
}

watch(quantity, clearPreview)
watch(() => user.userId, restore, { immediate: true })
onMounted(() => { void loadTrain(); void loadSeat() })
</script>

<template>
  <div class="page-heading-band"><div class="container">
    <div class="breadcrumb"><RouterLink to="/">车票预订</RouterLink><span aria-hidden="true">/</span><RouterLink to="/trains">车次查询</RouterLink><span aria-hidden="true">/</span><span>确认购票</span></div>
    <h1>确认购票</h1>
  </div></div>

  <div class="container page-body">
    <StatusPanel :loading="trainLoading && !train" :error="!train ? trainError : undefined" @retry="loadTrain()">
      <div v-if="train" class="booking-columns">
        <div class="booking-main">
          <div v-if="trainError" class="notice text-error" role="alert">
            {{ trainError }} 当前显示上次读取的库存。
            <button type="button" class="button secondary small" @click="loadTrain()">重试库存</button>
          </div>
          <section class="surface content-card">
            <div class="section-heading"><div class="title-with-icon"><span class="square-icon"><TrainFront :size="22" /></span><div><h2>{{ train.id }} 车次</h2><p>行程信息</p></div></div></div>
            <div class="booking-route">
              <span><small>出发站</small><strong>{{ train.from_station }}</strong></span><ArrowRight :size="25" />
              <span><small>到达站</small><strong>{{ train.to_station }}</strong></span>
            </div>
            <div class="booking-inventory"><Armchair :size="17" /> 余票 {{ train.available_seats }} 张 <span>·</span> 总座位 {{ train.total_seats }}</div>
          </section>

          <section class="surface content-card">
            <div class="section-heading">
              <div><h2>座位占用</h2><p>由后台自动分配座位</p></div>
              <button class="button secondary small" type="button" :disabled="seatLoading" @click="refreshSeats"><RefreshCw :size="16" />刷新</button>
            </div>
            <StatusPanel :loading="seatLoading && !seat" :error="seatError" @retry="refreshSeats">
              <BitmapGrid v-if="seat" :key="id" :bitmap="preview?.before ?? seat.bitmap" :preview="preview?.seat_numbers" :previous="previous" />
              <button v-if="seat" class="button secondary small" type="button" :disabled="!validQuantity || previewLoading || seatLoading || locked" @click="loadPreview(true)"><FlaskConical :size="17" />{{ previewLoading ? '正在预演…' : '预演座位分配' }}</button>
              <p v-if="previewError" class="text-error" role="alert">{{ previewError }}</p>
              <p v-if="preview" class="notice" role="status">{{ preview.success ? `预演座位 ${preview.seat_numbers.join('、')}。` : '当前快照的空闲座位不足。' }}预演不会占座，最终分配以订单为准。</p>
            </StatusPanel>
          </section>
        </div>

        <aside class="surface content-card booking-summary">
          <h2>预订信息</h2>
          <form @submit.prevent="validQuantity && submit(user.userId, quantity)">
            <dl class="booking-facts">
              <div><dt>演示用户 ID</dt><dd>{{ user.userId }}</dd></div>
              <div><dt>单张票价</dt><dd>{{ money(train.price_cents) }}</dd></div>
            </dl>
            <label class="quantity-label" for="quantity">购买数量</label>
            <div class="stepper">
              <button type="button" class="icon-button" aria-label="减少购买数量" :disabled="locked || quantity <= 1" @click="quantity--"><Minus :size="17" /></button>
              <input id="quantity" v-model.number="quantity" type="number" min="1" :max="Math.max(1, maxQuantity)" required :disabled="locked || maxQuantity === 0" />
              <button type="button" class="icon-button" aria-label="增加购买数量" :disabled="locked || quantity >= maxQuantity" @click="quantity++"><Plus :size="17" /></button>
            </div>
            <p class="muted subtext">{{ maxQuantity ? `本次最多可购买 ${maxQuantity} 张` : '当前车次已售罄' }}</p>
            <div class="estimate">
              <span>{{ order ? '订单总额' : '预计总价' }}</span>
              <strong>{{ order ? money(order.total_amount_cents) : validQuantity ? money(train.price_cents * quantity) : '—' }}</strong>
            </div>
            <button v-if="!locked" type="submit" class="button primary full" :disabled="!validQuantity || trainLoading || !!trainError">提交购票</button>
          </form>

          <div v-if="phase !== 'idle'" class="purchase-feedback" aria-live="polite">
            <p v-if="phase === 'submitting'" class="inline-icon"><Clock3 :size="17" />正在提交购票请求…</p>
            <template v-else-if="phase === 'waiting' || phase === 'paused'">
              <p class="inline-icon"><Clock3 :size="17" />任务 #{{ taskId }} · {{ task ? taskLabels[task.status] : '待查询' }}</p>
              <p v-if="error" class="text-error">{{ error }}</p>
              <p v-if="phase === 'paused'" class="muted subtext">停止等待后，后台任务仍可能继续执行。</p>
              <button v-if="phase === 'waiting'" type="button" class="button secondary small" @click="stopWaiting">停止等待</button>
              <button v-else type="button" class="button secondary small" @click="resume">继续查询任务</button>
            </template>
            <p v-else-if="phase === 'failed'" class="text-error">{{ error }}</p>
            <template v-else-if="phase === 'unknown'">
              <p class="text-error">{{ error || '上一次提交的结果待确认。' }} 请先查看订单，避免重复下单。</p>
              <div class="inline-controls"><RouterLink class="button secondary small" to="/orders">查看订单</RouterLink><button type="button" class="button secondary small" @click="resetUnknown">重新开始</button></div>
            </template>
            <template v-else-if="phase === 'success'">
              <p class="inline-icon text-success"><CircleCheck :size="18" />购票成功 · 任务 #{{ taskId }}</p>
              <button v-if="maxQuantity" type="button" class="button secondary small" @click="startAnother">再买一笔</button>
            </template>
          </div>
        </aside>

        <section v-if="order" class="booking-order" aria-label="购票结果">
          <OrderCard :order="order" link />
        </section>
      </div>
    </StatusPanel>
  </div>
</template>
