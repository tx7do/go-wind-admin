<template>
  <!-- 品牌标识「旋涡 Vortex」v3（对齐 react / vue-element 基准）：
       中心旋涡主标 + 微玻璃内环托底 + 双层精密同心轨道 + 渐变流光弧线 + 轨道微光点。
       去掉旧版粗弯钩风痕与手绘描边 GOWIND（改为 HTML 锐利无衬线眉标）。 -->
  <svg
    class="gw-slogan"
    viewBox="0 0 360 360"
    xmlns="http://www.w3.org/2000/svg"
    role="img"
    aria-label="GoWind 风行"
  >
    <defs>
      <linearGradient
        id="gw-slogan-grad"
        gradientUnits="userSpaceOnUse"
        x1="40"
        y1="40"
        x2="472"
        y2="472"
      >
        <stop offset="0" stop-color="var(--brand-grad-light)" />
        <stop offset="0.52" stop-color="var(--brand-grad-mid)" />
        <stop offset="1" stop-color="var(--brand-grad-deep)" />
      </linearGradient>
      <radialGradient id="gw-slogan-glow" cx="0.5" cy="0.5" r="0.5">
        <stop offset="0" stop-color="var(--brand-grad-mid)" stop-opacity="0.26" />
        <stop offset="0.48" stop-color="var(--brand-primary)" stop-opacity="0.1" />
        <stop offset="1" stop-color="var(--brand-primary)" stop-opacity="0" />
      </radialGradient>
      <radialGradient id="gw-core-glass" cx="0.5" cy="0.35" r="0.65">
        <stop offset="0" stop-color="var(--brand-grad-light)" stop-opacity="0.14" />
        <stop offset="0.65" stop-color="var(--brand-grad-mid)" stop-opacity="0.05" />
        <stop offset="1" stop-color="var(--brand-grad-deep)" stop-opacity="0.02" />
      </radialGradient>
      <linearGradient id="gw-arc-grad-1" x1="180" y1="56" x2="304" y2="180" gradientUnits="userSpaceOnUse">
        <stop offset="0" stop-color="var(--brand-grad-light)" stop-opacity="0.9" />
        <stop offset="0.55" stop-color="var(--brand-grad-mid)" stop-opacity="0.35" />
        <stop offset="1" stop-color="var(--brand-grad-mid)" stop-opacity="0" />
      </linearGradient>
      <linearGradient id="gw-arc-grad-2" x1="180" y1="304" x2="56" y2="180" gradientUnits="userSpaceOnUse">
        <stop offset="0" stop-color="var(--brand-grad-light)" stop-opacity="0.7" />
        <stop offset="0.55" stop-color="var(--brand-grad-mid)" stop-opacity="0.25" />
        <stop offset="1" stop-color="var(--brand-grad-mid)" stop-opacity="0" />
      </linearGradient>
      <filter id="gw-vortex-glow" x="-30%" y="-30%" width="160%" height="160%">
        <feDropShadow dx="0" dy="0" stdDeviation="10" flood-color="#006BE6" flood-opacity="0.34" />
      </filter>
    </defs>

    <circle class="gw-glow" cx="180" cy="180" r="172" fill="url(#gw-slogan-glow)" />

    <circle
      class="gw-ring-outer"
      cx="180"
      cy="180"
      r="156"
      fill="none"
      stroke="var(--brand-grad-mid)"
      stroke-opacity="0.18"
      stroke-width="1"
      stroke-dasharray="2 10"
      stroke-linecap="round"
    />

    <circle
      cx="180"
      cy="180"
      r="124"
      fill="none"
      stroke="var(--brand-grad-mid)"
      stroke-opacity="0.16"
      stroke-width="1"
    />

    <g class="gw-arc-group">
      <path
        d="M 180 56 A 124 124 0 0 1 304 180"
        fill="none"
        stroke="url(#gw-arc-grad-1)"
        stroke-width="2"
        stroke-linecap="round"
      />
      <path
        d="M 180 304 A 124 124 0 0 1 56 180"
        fill="none"
        stroke="url(#gw-arc-grad-2)"
        stroke-width="1.75"
        stroke-linecap="round"
      />
      <circle cx="180" cy="56" r="5.5" fill="var(--brand-grad-light)" opacity="0.22" />
      <circle cx="180" cy="56" r="2.6" fill="var(--brand-grad-light)" opacity="0.92" />
      <circle cx="180" cy="304" r="4.5" fill="var(--brand-grad-mid)" opacity="0.2" />
      <circle cx="180" cy="304" r="2.2" fill="var(--brand-grad-light)" opacity="0.72" />
    </g>

    <g class="gw-orbit-outer">
      <circle cx="336" cy="180" r="2.5" fill="var(--brand-grad-light)" opacity="0.55" />
      <circle cx="70" cy="70" r="2" fill="var(--brand-grad-mid)" opacity="0.45" />
    </g>

    <circle
      cx="180"
      cy="180"
      r="88"
      fill="url(#gw-core-glass)"
      stroke="var(--brand-grad-light)"
      stroke-opacity="0.22"
      stroke-width="1"
    />

    <g class="gw-vortex" filter="url(#gw-vortex-glow)">
      <g
        transform="translate(85.28, 85.28) scale(0.37)"
        fill="none"
        stroke="url(#gw-slogan-grad)"
        stroke-linecap="round"
      >
        <path d="M241 431 A176 176 0 1 1 408 344" stroke-width="84" />
        <path d="M264 199 A58 58 0 1 1 204 282" stroke-width="54" />
      </g>
    </g>
  </svg>
</template>

<style scoped>
.gw-glow,
.gw-ring-outer,
.gw-arc-group,
.gw-orbit-outer,
.gw-vortex {
  transform-box: view-box;
  transform-origin: 180px 180px;
}
.gw-glow {
  animation: gw-breathe 8s ease-in-out infinite alternate;
}
.gw-ring-outer {
  animation: gw-spin 72s linear infinite reverse;
}
.gw-arc-group {
  animation: gw-spin 24s linear infinite;
}
.gw-orbit-outer {
  animation: gw-spin 44s linear infinite reverse;
}
.gw-vortex {
  animation: gw-spin 28s linear infinite;
}
@keyframes gw-spin {
  to {
    transform: rotate(360deg);
  }
}
@keyframes gw-breathe {
  from {
    transform: scale(0.97);
    opacity: 0.78;
  }
  to {
    transform: scale(1.04);
    opacity: 1;
  }
}
@media (prefers-reduced-motion: reduce) {
  .gw-glow,
  .gw-ring-outer,
  .gw-arc-group,
  .gw-orbit-outer,
  .gw-vortex {
    animation: none;
  }
}
</style>
