<script setup lang="ts">
import type { ToolbarType } from './types';

import { Icon } from '@iconify/vue';
import { preferences, usePreferences } from '@vben/preferences';

import { Copyright } from '../basic/copyright';
import AuthenticationFormView from './form.vue';
import SloganIcon from './icons/slogan.vue';
import Toolbar from './toolbar.vue';

interface BrandFeature {
  icon: string;
  label: string;
}

interface Props {
  appName?: string;
  logo?: string;
  pageTitle?: string;
  pageDescription?: string;
  sloganImage?: string;
  features?: BrandFeature[];
  toolbar?: boolean;
  copyright?: boolean;
  toolbarList?: ToolbarType[];
}

withDefaults(defineProps<Props>(), {
  appName: '',
  copyright: true,
  features: () => [],
  logo: '',
  pageDescription: '',
  pageTitle: '',
  sloganImage: '',
  toolbar: true,
  toolbarList: () => ['color', 'language', 'layout', 'theme'],
});

const { authPanelCenter, authPanelLeft, authPanelRight, isDark } =
  usePreferences();
</script>

<template>
  <div
    :class="{ dark: isDark }"
    class="flex min-h-full flex-1 select-none overflow-x-hidden"
  >
    <template v-if="toolbar">
      <slot name="toolbar">
        <Toolbar :toolbar-list="toolbarList" />
      </slot>
    </template>
    <!-- 左侧认证面板 -->
    <AuthenticationFormView
      v-if="authPanelLeft"
      class="min-h-full w-2/5 flex-1"
      transition-name="slide-left"
    >
      <template v-if="copyright" #copyright>
        <div class="lg:hidden">
          <slot name="copyright">
            <Copyright
              v-if="preferences.copyright.enable"
              v-bind="preferences.copyright"
            />
          </slot>
        </div>
      </template>
    </AuthenticationFormView>

    <!-- 头部 Logo 和应用名称 -->
    <div v-if="logo || appName" class="absolute left-0 top-0 z-10 flex flex-1">
      <div
        class="text-foreground lg:text-foreground ml-4 mt-4 flex flex-1 items-center sm:left-6 sm:top-6"
      >
        <img v-if="logo" :alt="appName" :src="logo" class="mr-2" width="42" />
        <p v-if="appName" class="text-xl font-medium">
          {{ appName }}
        </p>
      </div>
    </div>

    <!-- 系统介绍（对齐 react / vue-element：居中径向微光 + 点阵纹理 + 220px 旋涡主标 + GOWIND 眉标 + 2x2 特性胶囊 + 底部版权） -->
    <div v-if="!authPanelCenter" class="relative hidden w-0 flex-1 lg:block">
      <div class="login-brand-panel bg-background-deep absolute inset-0 h-full w-full overflow-hidden">
        <div class="login-brand-grid pointer-events-none absolute inset-0"></div>
        <div class="flex-col-center -enter-x relative z-10 h-full px-8">
          <template v-if="sloganImage">
            <img
              :alt="appName"
              :src="sloganImage"
              class="mb-2.5 h-[220px] w-[220px] object-contain"
            />
          </template>
          <SloganIcon v-else :alt="appName" class="mb-2.5 h-[220px] w-[220px]" />

          <div class="login-brand-wordmark">GOWIND</div>
          <div class="text-foreground mb-3 text-center text-[28px] font-bold tracking-[0.4px]">
            {{ pageTitle }}
          </div>
          <div class="text-muted-foreground mb-7 text-center text-[15px] leading-relaxed">
            {{ pageDescription }}
          </div>

          <div v-if="features.length > 0" class="login-brand-features">
            <span
              v-for="item in features"
              :key="item.label"
              class="login-brand-feature-pill"
            >
              <Icon :icon="item.icon" class="feature-icon" />
              <span>{{ item.label }}</span>
            </span>
          </div>
        </div>

        <!-- 桌面端版权置于品牌区底部，右侧专注表单 -->
        <div
          v-if="copyright && preferences.copyright.enable"
          class="text-muted-foreground absolute bottom-6 left-0 right-0 z-10 flex justify-center text-xs"
        >
          <slot name="copyright">
            <Copyright v-bind="preferences.copyright" />
          </slot>
        </div>
      </div>
    </div>

    <!-- 中心认证面板 -->
    <div v-if="authPanelCenter" class="flex-center relative w-full">
      <div class="login-background absolute left-0 top-0 size-full"></div>
      <AuthenticationFormView
        class="md:bg-background shadow-primary/5 shadow-float w-full rounded-3xl pb-20 md:w-2/3 lg:w-1/2 xl:w-[36%]"
      >
        <template v-if="copyright" #copyright>
          <slot name="copyright">
            <Copyright
              v-if="preferences.copyright.enable"
              v-bind="preferences.copyright"
            />
          </slot>
        </template>
      </AuthenticationFormView>
    </div>

    <!-- 右侧认证面板（56:44 布局，对齐 design-language.md §4） -->
    <AuthenticationFormView
      v-if="authPanelRight"
      class="min-h-full w-full lg:w-[44%] lg:min-w-[480px]"
    >
      <template v-if="copyright" #copyright>
        <div class="lg:hidden">
          <slot name="copyright">
            <Copyright
              v-if="preferences.copyright.enable"
              v-bind="preferences.copyright"
            />
          </slot>
        </div>
      </template>
    </AuthenticationFormView>
  </div>
</template>

<style scoped>
.login-brand-panel {
  background: linear-gradient(
    135deg,
    #f0f6ff 0%,
    color-mix(in srgb, hsl(var(--primary)) 11%, #eef4fc) 50%,
    #e6f0fd 100%
  );
}

.login-brand-grid {
  background-size: 28px 28px;
  background-image: radial-gradient(rgba(15, 23, 42, 0.08) 1px, transparent 1px);
  mask-image: radial-gradient(ellipse 68% 62% at 50% 46%, #000 10%, transparent 80%);
  -webkit-mask-image: radial-gradient(ellipse 68% 62% at 50% 46%, #000 10%, transparent 80%);
}

.login-brand-wordmark {
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.36em;
  padding-left: 0.36em;
  text-transform: uppercase;
  margin-bottom: 10px;
  color: var(--gowind-primary-text, hsl(var(--primary)));
}

.login-brand-features {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px 12px;
}

.login-brand-feature-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 7px 16px;
  border-radius: 999px;
  font-size: 13px;
  line-height: 1.4;
  white-space: nowrap;
  color: hsl(var(--foreground) / 0.78);
  background: rgba(255, 255, 255, 0.72);
  border: 1px solid rgba(15, 23, 42, 0.08);
}

.login-brand-feature-pill .feature-icon {
  font-size: 14px;
  color: var(--gowind-primary-text, hsl(var(--primary)));
  flex-shrink: 0;
}

.login-background {
  background: linear-gradient(
    154deg,
    hsl(var(--background-deep) / 8.2%) 30%,
    hsl(var(--primary) / 30%) 48%,
    hsl(var(--background-deep) / 8.2%) 64%
  );
  filter: blur(100px);
}

.dark {
  .login-brand-panel {
    background:
      radial-gradient(
        ellipse 75% 60% at 50% 42%,
        color-mix(in srgb, hsl(var(--primary)) 12%, hsl(var(--background-deep))) 0%,
        hsl(var(--background-deep)) 72%
      ),
      hsl(var(--background-deep));
  }

  .login-brand-grid {
    background-image: radial-gradient(rgba(255, 255, 255, 0.08) 1px, transparent 1px);
  }

  .login-brand-feature-pill {
    color: hsl(var(--muted-foreground));
    background: rgba(255, 255, 255, 0.04);
    border-color: rgba(255, 255, 255, 0.08);
  }

  .login-background {
    background: linear-gradient(
      154deg,
      hsl(var(--background-deep) / 8.2%) 30%,
      hsl(var(--primary) / 20%) 48%,
      hsl(var(--background-deep) / 8.2%) 64%
    );
    filter: blur(100px);
  }

  :deep(input::placeholder) {
    color: hsl(var(--muted-foreground));
  }
}
</style>
