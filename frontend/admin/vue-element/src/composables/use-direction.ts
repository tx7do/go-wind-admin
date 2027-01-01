import { ref } from "vue";

export type TextDirection = "ltr" | "rtl";

const STORAGE_KEY = "app_dir";

function readInitialDirection(): TextDirection {
  if (typeof window === "undefined") return "ltr";
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === "rtl" || saved === "ltr") return saved;
    if (document.documentElement.getAttribute("dir") === "rtl") return "rtl";
  } catch (e) {
    // localStorage 不可用（隐私模式等）时回退默认值
    console.warn("[direction] failed to read persisted direction:", e);
  }
  return "ltr";
}

function applyDirection(dir: TextDirection) {
  if (typeof document !== "undefined") {
    document.documentElement.setAttribute("dir", dir);
  }
  try {
    localStorage.setItem(STORAGE_KEY, dir);
  } catch (e) {
    // localStorage 不可用（隐私模式等）时忽略持久化失败
    console.warn("[direction] failed to persist direction:", e);
  }
}

const direction = ref<TextDirection>(readInitialDirection());

export function useDirection() {
  const setDirection = (next: TextDirection) => {
    direction.value = next;
    applyDirection(next);
  };

  const toggleDirection = () => {
    setDirection(direction.value === "rtl" ? "ltr" : "rtl");
  };

  return {
    direction,
    setDirection,
    toggleDirection,
  };
}
