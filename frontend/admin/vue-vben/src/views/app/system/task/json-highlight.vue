<script lang="ts" setup>
import { computed } from 'vue';

import {
  formatMaybeJson,
  JSON_TOKEN_CLASS,
  tokenizeJson,
} from './task-format';

const props = withDefaults(
  defineProps<{
    className?: string;
    format?: boolean;
    value?: null | string;
  }>(),
  {
    className:
      'm-0 whitespace-pre-wrap break-all font-mono text-xs leading-relaxed',
    format: true,
    value: '',
  },
);

const tokens = computed(() => {
  const display = props.format
    ? formatMaybeJson(props.value)
    : (props.value ?? '');
  if (!display) return [];
  return tokenizeJson(display);
});
</script>

<template>
  <pre v-if="tokens.length > 0" :class="props.className"><span
      v-for="(tok, idx) in tokens"
      :key="idx"
      :class="JSON_TOKEN_CLASS[tok.type]"
    >{{ tok.text }}</span></pre>
</template>
