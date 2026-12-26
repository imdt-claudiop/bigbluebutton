import { test } from '../core/setup/fixtures';
import { ExcalidrawSync } from './sync';

// Element sync of the Excalidraw whiteboard through bbb-whiteboard-server
// (docs/whiteboard-excalidraw/DESIGN.md 6 and 7). Runs in the Chromium project.
test.describe.parallel('Excalidraw whiteboard sync', { tag: '@ci' }, () => {
  test.beforeEach(({ browserName }) => {
    test.skip(browserName !== 'chromium', 'Chromium only, like the whiteboard suite');
  });

  test('Two writers drawing at the same time', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.twoWritersAtOnce();
  });

  test('Another user sees a stroke while it is being drawn', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.previewWhileDrawing();
  });

  test('Concurrent edit of one element keeps both changes', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.concurrentEditOfOneElement();
  });

  test('A cleared stroke does not come back from its author', async ({ browser, context, page }, testInfo) => {
    await ExcalidrawSync.prepareVersionTies(page);
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.clearAfterOwnStroke();
  });

  test('A clear wins over a drag that ended where it started', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.clearAfterDragBackToStart();
  });

  test('A redo before the undo is acked is kept', async ({ browser, context, page }, testInfo) => {
    await ExcalidrawSync.prepareSlowServer(page);
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.redoBeforeTheUndoIsAcked();
  });

  test('Moving a shape back before the move is acked is kept', async ({ browser, context, page }, testInfo) => {
    await ExcalidrawSync.prepareSlowServer(page);
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.moveBackBeforeTheMoveIsAcked();
  });

  test('Reconnect in the middle of a stroke', async ({ browser, context, page }, testInfo) => {
    await ExcalidrawSync.prepareReconnect(page);
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.reconnectMidStroke();
  });

  test('Three writers drawing continuously at the same time', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.sustainedConcurrentDrawing();
  });

  test('Drawing while the connection is down converges without reload', async ({
    browser,
    context,
    page,
  }, testInfo) => {
    await ExcalidrawSync.prepareReconnect(context);
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.offlineDrawingConverges();
  });

  test('Late join gets the whole page', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initModPage(page, { testInfo });
    await sync.lateJoin();
  });

  test('Presenter change', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.presenterChange();
  });

  test('Write access revoked', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.writeAccessRevoked();
  });

  test('A stroke drawn fast keeps its end', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.fastStrokeKeepsItsEnd();
  });

  test('Pasted and dropped images are refused', async ({ browser, context, page }, testInfo) => {
    const sync = new ExcalidrawSync(browser, context);
    await sync.initPages(page, testInfo);
    await sync.imagePasteAndDropRefused();
  });
});
