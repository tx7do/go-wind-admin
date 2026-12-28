<template>
  <ElAvatar
    :src="avatarSrc || undefined"
    :size="size"
    class="shrink-0"
    :style="avatarStyle"
  >
    <span v-if="!avatarSrc">{{ initial }}</span>
  </ElAvatar>
</template>

<script setup lang="ts">
import { computed } from "vue";
import { ElAvatar } from "element-plus";

import {
  getTelegramAvatarBackground,
  getUserAvatarInitial,
  TELEGRAM_AVATAR_TEXT_SHADOW,
} from "@/utils";

export interface UserAvatarSubject {
  id?: string | number | null;
  avatar?: string | null;
  realname?: string | null;
  nickname?: string | null;
  username?: string | null;
}

const props = withDefaults(
  defineProps<{
    user?: UserAvatarSubject | null;
    src?: string | null;
    name?: string | null;
    seed?: string | number | null;
    size?: number;
    fontSize?: number;
  }>(),
  {
    user: null,
    src: null,
    name: null,
    seed: null,
    size: 32,
    fontSize: undefined,
  },
);

const avatarSrc = computed(() => props.src ?? props.user?.avatar ?? undefined);

const initial = computed(() => {
  if (props.name) {
    return Array.from(props.name.trim())[0]?.toUpperCase() ?? "?";
  }
  return getUserAvatarInitial(props.user);
});

const avatarStyle = computed(() => {
  if (avatarSrc.value) return undefined;
  const fallbackName =
    props.name ?? props.user?.realname ?? props.user?.nickname ?? props.user?.username ?? undefined;
  const computedFontSize = props.fontSize ?? Math.max(11, Math.round(props.size * 0.42));
  return {
    background: getTelegramAvatarBackground(props.seed ?? props.user?.id, fallbackName),
    color: "#fff",
    fontSize: `${computedFontSize}px`,
    fontWeight: props.size >= 48 ? 700 : 600,
    textShadow: TELEGRAM_AVATAR_TEXT_SHADOW,
  };
});
</script>
