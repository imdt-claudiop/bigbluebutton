import React, { useSyncExternalStore } from 'react';
import {
  beforeEach, describe, expect, it, vi,
} from 'vitest';
import { act, render, renderHook } from '@testing-library/react';
import { INITIAL_INPUT_STATE } from '../initState';
import { LAYOUT_TYPE, DEVICE_TYPE } from '../enums';

// The layout state is a plain object here: layoutSelect / layoutSelectInput read from it.
const state = vi.hoisted(() => ({
  current: {} as Record<string, unknown>,
  presenter: false,
  waitLayout: false,
  storedDock: undefined as undefined | { width: number; height: number },
  listeners: new Set<() => void>(),
}));

const subscribeLayout = (cb: () => void) => {
  state.listeners.add(cb);
  return () => state.listeners.delete(cb);
};

vi.mock('../context', () => ({
  layoutSelect: (selector: (s: unknown) => unknown) => useSyncExternalStore(
    subscribeLayout,
    () => selector(state.current),
  ),
  layoutSelectInput: (selector: (s: unknown) => unknown) => useSyncExternalStore(
    subscribeLayout,
    () => selector((state.current as { input: unknown }).input),
  ),
}));
vi.mock('../utils', () => ({
  getWaitLayout: () => state.waitLayout,
  isPhoneLandscape: () => false,
}));
vi.mock('/imports/ui/services/features', () => ({ useIsPresentationEnabled: () => true }));
vi.mock('/imports/ui/services/storage/hooks', () => ({
  useStorageKey: () => state.storedDock,
  STORAGES: { SESSION: 'session' },
}));
vi.mock('/imports/ui/core/hooks/useCurrentUser', () => ({
  default: () => ({ data: { presenter: state.presenter } }),
}));

// eslint-disable-next-line import/first
import useLayoutShell from './useLayoutShell';
// eslint-disable-next-line import/first
import LayoutShell from './LayoutShell';
// eslint-disable-next-line import/first
import {
  LayoutShellContext, MediaBoxCollapseContext, useMediaBoxCollapse, useShellState,
} from './context';

const setLayout = (overrides: { input?: Record<string, unknown>; layout?: Record<string, unknown> } = {}) => {
  state.current = {
    layoutType: LAYOUT_TYPE.UNIFIED_LAYOUT,
    deviceType: DEVICE_TYPE.DESKTOP,
    isRTL: false,
    fullscreen: { element: '', group: '' },
    ...overrides.layout,
    input: { ...INITIAL_INPUT_STATE, ...overrides.input },
  };
};

describe('useLayoutShell', () => {
  beforeEach(() => {
    state.presenter = false;
    state.waitLayout = false;
    state.storedDock = undefined;
    setLayout();
  });

  it('describes the layout state as #layout attributes', () => {
    const { result } = renderHook(() => useLayoutShell());
    expect(result.current.attributes['data-layout']).toBe(LAYOUT_TYPE.UNIFIED_LAYOUT);
    expect(result.current.attributes['data-device']).toBe(DEVICE_TYPE.DESKTOP);
    expect(result.current.attributes['data-navbar']).toBe('full');
    expect(result.current.state?.layoutType).toBe(LAYOUT_TYPE.UNIFIED_LAYOUT);
    expect(typeof result.current.mediaOnlyAreaRef).toBe('function');
  });

  it('holds the layout type back while an enforced layout loads, and halves the nav bar on request', () => {
    state.waitLayout = true;
    setLayout({
      layout: { layoutLoading: true },
      input: { navBar: { ...INITIAL_INPUT_STATE.navBar, hideTopRow: true } },
    });
    const { result } = renderHook(() => useLayoutShell());
    expect(result.current.attributes['data-layout']).toBeUndefined();
    expect(result.current.attributes['data-navbar']).toBe('half');
  });

  it('carries the stored dock size, the presenter and the mediaOnly content ratio', () => {
    state.presenter = true;
    state.storedDock = { width: 0, height: 180 };
    setLayout({
      layout: { layoutType: LAYOUT_TYPE.MEDIA_ONLY },
      input: {
        cameraDock: { ...INITIAL_INPUT_STATE.cameraDock, numCameras: 1, position: 'contentTop' },
        presentation: {
          ...INITIAL_INPUT_STATE.presentation,
          isOpen: true,
          slidesLength: 1,
          currentSlide: { num: 1, size: { width: 400, height: 300 } },
        },
      },
    });
    const { result } = renderHook(() => useLayoutShell());
    expect(result.current.attributes['data-presenter']).toBe('');
    // no area measured yet (the area box is not rendered here)
    expect(result.current.attributes['data-media-only-fit']).toBe('width');
    expect(result.current.style['--bbb-media-only-ratio']).toBe(String(400 / 300));
  });
});

describe('useLayoutShell with a sparse layout input', () => {
  it('reads absent optional parts of the input as empty', () => {
    setLayout({
      input: {
        externalVideo: undefined,
        cameraDock: { ...INITIAL_INPUT_STATE.cameraDock, cameraOptimalGridSize: undefined },
        presentation: { ...INITIAL_INPUT_STATE.presentation, currentSlide: undefined },
        screenShare: { hasScreenShare: true },
        genericMainContent: { genericContentId: undefined },
      },
    });
    const { result } = renderHook(() => useLayoutShell());
    expect(result.current.style['--bbb-camera-grid-width']).toBeUndefined();
    expect(result.current.attributes['data-media-off']).toBeUndefined();
  });
});

describe('shell context', () => {
  it('defaults to a media box with an area and no state outside the app', () => {
    expect(renderHook(() => useMediaBoxCollapse()).result.current).toBe('none');
    expect(renderHook(() => useShellState()).result.current).toBeUndefined();
  });

  it('hands the regions what #layout carries', () => {
    const Probe = () => <span data-collapse={useMediaBoxCollapse()} />;
    const { container } = render(
      <MediaBoxCollapseContext.Provider value="zero">
        <Probe />
      </MediaBoxCollapseContext.Provider>,
    );
    expect(container.querySelector('span')?.getAttribute('data-collapse')).toBe('zero');

    const ShellProbe = () => <span data-layout-state={useShellState()?.layoutType ?? 'none'} />;
    const { container: shellContainer } = render(
      <LayoutShellContext.Provider
        value={{
          attributes: {},
          style: {},
          state: { layoutType: LAYOUT_TYPE.UNIFIED_LAYOUT } as never,
        }}
      >
        <ShellProbe />
      </LayoutShellContext.Provider>,
    );
    expect(shellContainer.querySelector('span')?.getAttribute('data-layout-state')).toBe(LAYOUT_TYPE.UNIFIED_LAYOUT);
  });

  it('skips re-rendering useMediaBoxCollapse consumers when unrelated shell attributes change', () => {
    setLayout({
      input: {
        sidebarContent: { ...INITIAL_INPUT_STATE.sidebarContent, isOpen: false },
      },
    });
    let renders = 0;
    const Probe = () => {
      renders += 1;
      return <span data-collapse={useMediaBoxCollapse()} />;
    };
    const stableProbe = <Probe />;
    const { container } = render(
      <LayoutShell>
        {stableProbe}
      </LayoutShell>,
    );
    expect(renders).toBe(1);
    expect(container.querySelector('span')?.getAttribute('data-collapse')).toBe('none');

    act(() => {
      setLayout({
        input: {
          sidebarContent: { ...INITIAL_INPUT_STATE.sidebarContent, isOpen: true },
        },
      });
      state.listeners.forEach((cb) => cb());
    });
    expect(renders).toBe(1);

    act(() => {
      setLayout({
        layout: { deviceType: DEVICE_TYPE.MOBILE },
        input: {
          sidebarContent: { ...INITIAL_INPUT_STATE.sidebarContent, isOpen: true },
        },
      });
      state.listeners.forEach((cb) => cb());
    });
    expect(renders).toBe(2);
    expect(container.querySelector('span')?.getAttribute('data-collapse')).toBe('zero');
  });
});

describe('LayoutShell', () => {
  beforeEach(() => {
    state.presenter = false;
    state.waitLayout = false;
    state.storedDock = undefined;
    setLayout({
      input: {
        sidebarContent: { ...INITIAL_INPUT_STATE.sidebarContent, isOpen: false },
      },
    });
  });

  it('updates #layout attributes without re-rendering children passed from the parent', () => {
    let childRenders = 0;
    let beforeRenders = 0;
    const Child = () => {
      childRenders += 1;
      return <div data-test="shell-child" />;
    };
    const Before = () => {
      beforeRenders += 1;
      return <div data-test="shell-before" />;
    };

    const { container } = render(
      <LayoutShell beforeLayout={<Before />}>
        <Child />
      </LayoutShell>,
    );

    const layout = container.querySelector('#layout');
    expect(layout?.hasAttribute('data-content-open')).toBe(false);
    expect(childRenders).toBe(1);
    expect(beforeRenders).toBe(1);

    act(() => {
      setLayout({
        input: {
          sidebarContent: { ...INITIAL_INPUT_STATE.sidebarContent, isOpen: true },
        },
      });
      state.listeners.forEach((cb) => cb());
    });

    expect(layout?.hasAttribute('data-content-open')).toBe(true);
    expect(childRenders).toBe(1);
    expect(beforeRenders).toBe(1);
  });
});
