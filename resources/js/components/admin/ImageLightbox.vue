<script setup lang="ts">
import {
  ChevronLeft,
  ChevronRight,
  Download,
  RotateCw,
  X,
  ZoomIn,
  ZoomOut,
  Maximize2,
} from 'lucide-vue-next'
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useI18n } from '@/composables/useI18n'

export interface LightboxImage {
  url: string
  name: string
}

const props = defineProps<{
  open: boolean
  images: LightboxImage[]
  initialIndex: number
}>()

const emit = defineEmits<{
  close: []
}>()

const { t } = useI18n()
const currentIndex = ref(0)
const scale = ref(1)
const rotate = ref(0)
const translateX = ref(0)
const translateY = ref(0)
const dragging = ref(false)
const dragStartX = ref(0)
const dragStartY = ref(0)

const current = computed(() => props.images[currentIndex.value] ?? null)

function resetTransform() {
  scale.value = 1
  rotate.value = 0
  translateX.value = 0
  translateY.value = 0
}

watch(
  () => [props.open, props.initialIndex] as const,
  ([isOpen, idx]) => {
    if (isOpen) {
      currentIndex.value = Math.max(0, Math.min(idx, props.images.length - 1))
      resetTransform()
    }
  },
)

function prev() {
  if (props.images.length <= 1) return
  currentIndex.value = (currentIndex.value - 1 + props.images.length) % props.images.length
  resetTransform()
}

function next() {
  if (props.images.length <= 1) return
  currentIndex.value = (currentIndex.value + 1) % props.images.length
  resetTransform()
}

function zoomIn() {
  scale.value = Math.min(4, +(scale.value + 0.35).toFixed(2))
}

function zoomOut() {
  scale.value = Math.max(0.4, +(scale.value - 0.35).toFixed(2))
  if (scale.value <= 1) {
    translateX.value = 0
    translateY.value = 0
  }
}

function rotateRight() {
  rotate.value = (rotate.value + 90) % 360
}

function onWheel(e: WheelEvent) {
  e.preventDefault()
  if (e.deltaY < 0) zoomIn()
  else zoomOut()
}

function onPointerDown(e: MouseEvent) {
  if (scale.value <= 1) return
  dragging.value = true
  dragStartX.value = e.clientX - translateX.value
  dragStartY.value = e.clientY - translateY.value
}

function onPointerMove(e: MouseEvent) {
  if (!dragging.value) return
  translateX.value = e.clientX - dragStartX.value
  translateY.value = e.clientY - dragStartY.value
}

function onPointerUp() {
  dragging.value = false
}

function onKeyDown(e: KeyboardEvent) {
  if (!props.open) return
  if (e.key === 'Escape') emit('close')
  else if (e.key === 'ArrowLeft') prev()
  else if (e.key === 'ArrowRight') next()
  else if (e.key === '+' || e.key === '=') zoomIn()
  else if (e.key === '-') zoomOut()
}

onMounted(() => {
  window.addEventListener('keydown', onKeyDown)
  window.addEventListener('mousemove', onPointerMove)
  window.addEventListener('mouseup', onPointerUp)
})
onUnmounted(() => {
  window.removeEventListener('keydown', onKeyDown)
  window.removeEventListener('mousemove', onPointerMove)
  window.removeEventListener('mouseup', onPointerUp)
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="open && current"
      class="fixed inset-0 z-50 bg-black/90 backdrop-blur-xs flex flex-col select-none text-white"
      @wheel.prevent="onWheel"
    >
      <!-- Top toolbar -->
      <div class="h-14 px-4 flex items-center justify-between bg-black/40 border-b border-white/10 shrink-0">
        <div class="flex items-center gap-3 min-w-0">
          <span class="text-xs font-mono text-white/70 shrink-0">
            {{ currentIndex + 1 }} / {{ images.length }}
          </span>
          <span class="text-sm font-medium truncate">{{ current.name }}</span>
        </div>

        <div class="flex items-center gap-1">
          <button
            type="button"
            class="h-9 w-9 rounded-md hover:bg-white/10 flex items-center justify-center cursor-pointer"
            :title="t('media.zoomOut')"
            @click="zoomOut"
          >
            <ZoomOut class="h-4 w-4" />
          </button>
          <span class="text-xs font-mono w-12 text-center text-white/80">
            {{ Math.round(scale * 100) }}%
          </span>
          <button
            type="button"
            class="h-9 w-9 rounded-md hover:bg-white/10 flex items-center justify-center cursor-pointer"
            :title="t('media.zoomIn')"
            @click="zoomIn"
          >
            <ZoomIn class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="h-9 w-9 rounded-md hover:bg-white/10 flex items-center justify-center cursor-pointer"
            :title="t('media.rotate')"
            @click="rotateRight"
          >
            <RotateCw class="h-4 w-4" />
          </button>
          <button
            type="button"
            class="h-9 w-9 rounded-md hover:bg-white/10 flex items-center justify-center cursor-pointer"
            :title="t('media.resetZoom')"
            @click="resetTransform"
          >
            <Maximize2 class="h-4 w-4" />
          </button>
          <a
            :href="current.url"
            :download="current.name"
            class="h-9 w-9 rounded-md hover:bg-white/10 flex items-center justify-center"
            :title="t('media.download')"
          >
            <Download class="h-4 w-4" />
          </a>
          <button
            type="button"
            class="h-9 w-9 rounded-md hover:bg-white/15 flex items-center justify-center ml-1 cursor-pointer"
            :title="t('common.cancel')"
            @click="emit('close')"
          >
            <X class="h-5 w-5" />
          </button>
        </div>
      </div>

      <!-- Main canvas -->
      <div
        class="flex-1 relative flex items-center justify-center overflow-hidden"
        @click.self="emit('close')"
      >
        <button
          v-if="images.length > 1"
          type="button"
          class="absolute left-4 z-10 h-11 w-11 rounded-full bg-black/50 hover:bg-black/80 border border-white/15 flex items-center justify-center cursor-pointer"
          @click.stop="prev"
        >
          <ChevronLeft class="h-6 w-6" />
        </button>

        <img
          :src="current.url"
          :alt="current.name"
          draggable="false"
          :class="[
            'max-h-[78vh] max-w-[88vw] object-contain rounded shadow-2xl',
            dragging ? '' : 'transition-transform duration-150',
            scale > 1 ? 'cursor-grab active:cursor-grabbing' : 'cursor-zoom-in',
          ]"
          :style="{
            transform: `translate(${translateX}px, ${translateY}px) scale(${scale}) rotate(${rotate}deg)`,
          }"
          @mousedown="onPointerDown"
          @dblclick="scale > 1 ? resetTransform() : zoomIn()"
        />

        <button
          v-if="images.length > 1"
          type="button"
          class="absolute right-4 z-10 h-11 w-11 rounded-full bg-black/50 hover:bg-black/80 border border-white/15 flex items-center justify-center cursor-pointer"
          @click.stop="next"
        >
          <ChevronRight class="h-6 w-6" />
        </button>
      </div>

      <!-- Bottom thumbnail strip -->
      <div
        v-if="images.length > 1"
        class="h-20 px-4 py-2 bg-black/40 border-t border-white/10 flex items-center justify-center gap-2 overflow-x-auto shrink-0"
      >
        <button
          v-for="(img, idx) in images"
          :key="`${img.url}-${idx}`"
          type="button"
          :class="[
            'h-14 w-14 rounded overflow-hidden border-2 shrink-0 transition-opacity cursor-pointer',
            idx === currentIndex ? 'border-white opacity-100' : 'border-transparent opacity-50 hover:opacity-80',
          ]"
          @click="
            () => {
              currentIndex = idx
              resetTransform()
            }
          "
        >
          <img :src="img.url" :alt="img.name" class="h-full w-full object-cover" />
        </button>
      </div>
    </div>
  </Teleport>
</template>
