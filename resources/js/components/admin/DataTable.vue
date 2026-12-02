<script setup lang="ts" generic="TData">
import {
  type ColumnDef,
  FlexRender,
  getCoreRowModel,
  useVueTable,
} from '@tanstack/vue-table'

const props = defineProps<{
  columns: ColumnDef<TData, unknown>[]
  data: TData[]
  emptyText?: string
}>()

const table = useVueTable({
  get data() {
    return props.data
  },
  get columns() {
    return props.columns
  },
  getCoreRowModel: getCoreRowModel(),
})
</script>

<template>
  <div class="overflow-x-auto rounded-md border">
    <table class="w-full text-sm">
      <thead class="bg-muted/50 text-muted-foreground border-b">
        <tr v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id">
          <th
            v-for="header in headerGroup.headers"
            :key="header.id"
            class="h-10 px-4 text-left font-medium"
          >
            <FlexRender
              v-if="!header.isPlaceholder"
              :render="header.column.columnDef.header"
              :props="header.getContext()"
            />
          </th>
        </tr>
      </thead>
      <tbody class="divide-y">
        <tr v-for="row in table.getRowModel().rows" :key="row.id" class="hover:bg-muted/30">
          <td v-for="cell in row.getVisibleCells()" :key="cell.id" class="px-4 py-3">
            <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
          </td>
        </tr>
        <tr v-if="!table.getRowModel().rows.length">
          <td :colspan="columns.length" class="px-4 py-8 text-center text-muted-foreground">
            {{ emptyText || '暂无数据' }}
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
