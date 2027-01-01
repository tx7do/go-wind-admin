<template>
  <el-config-provider :locale="locale" :size="size">
    <!-- 开启水印-->
    <el-watermark
      :font="{ color: fontColor }"
      :content="showWatermark ? watermarkContent : ''"
      :z-index="9999"
      class="wh-full"
    >
      <router-view />
    </el-watermark>
    <!-- Vue Query Devtools（仅开发环境） -->
    <TanstackQueryDevtools v-if="isDev" :button-position="'bottom-left'" />
  </el-config-provider>
</template>

<script setup lang="ts">
import { computed, watch, watchEffect } from "vue";
import dayjs from "dayjs";
import "dayjs/locale/zh-cn";
import "dayjs/locale/zh-tw";
import "dayjs/locale/ja";
import "dayjs/locale/ko";
import "dayjs/locale/es";
import "dayjs/locale/fr";
import "dayjs/locale/ar-sa";
import "dayjs/locale/de";
import "dayjs/locale/pt-br";
import "dayjs/locale/ru";
import "dayjs/locale/vi";
import "dayjs/locale/th";
import "dayjs/locale/id";
import { TanstackQueryDevtools } from "@/plugins/vue-query";
import { APP_PREFIX } from "@/constants";
import { useDirection } from "@/composables/use-direction";
import { localeOptions } from "@/locales/options";
import { preferences, usePreferences } from "@go-wind/admin-element";
import type { SupportedLanguagesType } from "@go-wind/admin-element";

const { isDark, getElementPlusLocale } = usePreferences();
const { direction, setDirection } = useDirection();

// 界面语言 → dayjs 语言包（相对时间 fromNow、星期/月份名 dddd/MMMM 跟随全局 locale）
const DAYJS_LOCALES: Record<string, string> = {
  "zh-CN": "zh-cn",
  "en-US": "en",
  "zh-TW": "zh-tw",
  "ja-JP": "ja",
  "ko-KR": "ko",
  "es-ES": "es",
  "fr-FR": "fr",
  "ar-SA": "ar-sa",
  "de-DE": "de",
  "pt-BR": "pt-br",
  "ru-RU": "ru",
  "vi-VN": "vi",
  "th-TH": "th",
  "id-ID": "id",
};
watch(
  () => preferences.app.locale,
  (locale) => {
    dayjs.locale(DAYJS_LOCALES[locale as SupportedLanguagesType] ?? "en");
    const matched = localeOptions.find((item) => item.code === locale);
    if (matched?.dir === "rtl") setDirection("rtl");
    else if (matched) setDirection("ltr");
  },
  { immediate: true }
);

// 显式同步 data-theme="dark|light" 到 <html>：@go-wind/editor-vue 等库在未检测到 data-theme 时会
// 回退到 OS prefers-color-scheme: dark，导致「应用亮色 + 系统暗色」下代码编辑器误渲染为 vs-dark。
watchEffect(() => {
  if (typeof document !== "undefined") {
    document.documentElement.setAttribute("data-theme", isDark.value ? "dark" : "light");
    document.documentElement.setAttribute("dir", direction.value);
  }
});

const isDev = import.meta.env.DEV;

const locale = computed(() => getElementPlusLocale.value);
const showWatermark = computed(() => preferences.app.watermark);
const watermarkContent = APP_PREFIX;

/**
 * 组件尺寸：根据紧凑模式动态切换
 * compact=true → small（紧凑）
 * compact=false → default（默认）
 */
const size = computed(() => (preferences.app.compact ? "small" : "default"));

// 明亮/暗黑主题水印字体颜色适配
const fontColor = computed(() => {
  return isDark.value ? "rgba(255, 255, 255, .15)" : "rgba(0, 0, 0, .15)";
});
</script>
