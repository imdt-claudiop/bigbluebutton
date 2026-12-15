import React from 'react';
import { LAYOUT_TYPE } from '../enums';
import Styled from '../../app/styles';
import useLayoutShell from './useLayoutShell';
import { LayoutShellContext, MediaBoxCollapseContext } from './context';
import type { MediaBoxCollapse } from './selectors';

interface LayoutShellProps {
  beforeLayout?: React.ReactNode;
  renderMediaOnlyArea?: boolean;
  children: React.ReactNode;
}

/**
 * Owns the `useLayoutShell` subscription so `#layout` attributes and custom properties
 * update without re-rendering `App` or the child tree passed in from it.
 */
const LayoutShell: React.FC<LayoutShellProps> = ({
  beforeLayout,
  renderMediaOnlyArea = false,
  children,
}) => {
  const shell = useLayoutShell();
  const mediaBoxCollapse = (shell.attributes['data-media-box'] ?? 'none') as MediaBoxCollapse;

  return (
    <LayoutShellContext.Provider value={shell}>
      <MediaBoxCollapseContext.Provider value={mediaBoxCollapse}>
        {beforeLayout}
        <Styled.Layout
          id="layout"
          // the data attributes are data (layout/shell/shellState.ts), their set varies with the state
          // eslint-disable-next-line react/jsx-props-no-spreading
          {...shell.attributes}
          style={{
            width: '100%',
            height: '100%',
            ...shell.style,
          }}
        >
          {renderMediaOnlyArea && shell.attributes['data-layout'] === LAYOUT_TYPE.MEDIA_ONLY && (
            // the mediaOnly area, measured for the content fit (layout/shell/mediaOnlyFit.ts)
            <div data-layout-region="media-only-area" ref={shell.mediaOnlyAreaRef} />
          )}
          {children}
        </Styled.Layout>
      </MediaBoxCollapseContext.Provider>
    </LayoutShellContext.Provider>
  );
};

export default LayoutShell;
