import { create } from 'zustand';

export type TextDirection = 'ltr' | 'rtl';

const STORAGE_KEY = 'app_dir';

function readInitialDirection(): TextDirection {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === 'rtl' || saved === 'ltr') return saved;
    const htmlDir = document.documentElement.getAttribute('dir');
    if (htmlDir === 'rtl') return 'rtl';
  } catch (e) {
    // localStorage 不可用（隐私模式等）时回退默认值
    console.warn('[direction] failed to read persisted direction:', e);
  }
  return 'ltr';
}

function applyDirection(dir: TextDirection) {
  document.documentElement.setAttribute('dir', dir);
  try {
    localStorage.setItem(STORAGE_KEY, dir);
  } catch (e) {
    // localStorage 不可用（隐私模式等）时忽略持久化失败
    console.warn('[direction] failed to persist direction:', e);
  }
}

interface DirectionState {
  direction: TextDirection;
  setDirection: (dir: TextDirection) => void;
  toggleDirection: () => void;
}

export const useDirectionStore = create<DirectionState>((set, get) => ({
  direction: readInitialDirection(),
  setDirection: (dir) => {
    applyDirection(dir);
    set({ direction: dir });
  },
  toggleDirection: () => {
    const next: TextDirection = get().direction === 'rtl' ? 'ltr' : 'rtl';
    applyDirection(next);
    set({ direction: next });
  },
}));
