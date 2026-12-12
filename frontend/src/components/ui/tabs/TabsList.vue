<script setup lang="ts">
import type { TabsListProps } from "reka-ui"
import type { HTMLAttributes } from "vue"
import { reactiveOmit } from "@vueuse/core"
import { cn } from "@/lib/utils"
import { TabsList } from "reka-ui"

const props = defineProps<TabsListProps & { class?: HTMLAttributes["class"] }>()

const delegatedProps = reactiveOmit(props, "class")
</script>

<template>
  <TabsList
    data-slot="tabs-list"
    v-bind="delegatedProps"
    :class="cn(
      'bg-card text-muted-foreground border border-border inline-flex h-10 w-fit pointer-coarse:h-12 items-center justify-center rounded-full p-1 shadow-[0_2px_8px_rgb(25_21_40/0.04)]',
      props.class,
    )"
  >
    <slot />
  </TabsList>
</template>
