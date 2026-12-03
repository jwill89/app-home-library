<script setup lang="ts">
import { computed } from 'vue'
import {
  faBookOpenReader,
  faBooks,
  faBookSpine,
  faFileLines,
  faGift,
  faLayerGroup,
} from '@awesome.me/kit-4f2bd9b614/icons/classic/regular'
import { KitNavList } from '@jwill89/shared-components-vue'
import type { Sees } from '@/types'
import { useSession } from '@/stores/session'

// The library's books, the ones wanted, its series, its reading, the papers, and the books on
// the Stacks' shelves, under the one Library place in the navigation: those a visitor's link
// has anything for. The Books tab is marked on its own page alone, since every page is under `/`.
const session = useSession()
const all: { to: string; label: string; icon: typeof faBooks; needs: keyof Sees }[] = [
  { to: '/', label: 'Books', icon: faBooks, needs: 'books' },
  { to: '/wishlist', label: 'Wishlist', icon: faGift, needs: 'wishlist' },
  { to: '/series', label: 'Series', icon: faLayerGroup, needs: 'books' },
  { to: '/reading', label: 'Reading', icon: faBookOpenReader, needs: 'books' },
  { to: '/papers', label: 'Papers', icon: faFileLines, needs: 'papers' },
  { to: '/stacks', label: 'Stacks', icon: faBookSpine, needs: 'books' },
]
const icons = new Map(all.map((t) => [t.label, t.icon]))
const tabs = computed(() =>
  all
    .filter((t) => session.sees[t.needs])
    .map((t) => ({ to: t.to, label: t.label, exact: t.to === '/' })),
)
</script>

<template>
  <!-- A link of papers alone has one page, and no tabs to choose between. -->
  <KitNavList v-if="tabs.length > 1" label="Library" :items="tabs" horizontal class="mb-4">
    <template #icon="{ item }">
      <FontAwesomeIcon v-if="icons.get(item.label)" :icon="icons.get(item.label)!" />
    </template>
  </KitNavList>
</template>
