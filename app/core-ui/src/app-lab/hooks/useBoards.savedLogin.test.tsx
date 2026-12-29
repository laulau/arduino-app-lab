import { Board } from '@cloud-editor-mono/ui-components/lib/components-by-app/app-lab';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react';
import { ReactElement, ReactNode } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';

import { useBoardLifecycleStore } from '../store/boardLifecycle';
import { useBoards } from './useBoards';

const selectBoard = vi.fn();
const hasSavedPassword = vi.fn();

vi.mock(
  '@cloud-editor-mono/domain/src/services/services-by-app/app-lab',
  async () => ({
    ...(await vi.importActual<object>(
      '@cloud-editor-mono/domain/src/services/services-by-app/app-lab',
    )),
    eventsOn: (): (() => void) => (): void => undefined,
    getBoards: async (): Promise<Board[]> => [],
    isBoard: async (): Promise<boolean> => false,
    boardNeedsImageUpdate: async (): Promise<boolean> => false,
    selectBoard: (...args: unknown[]): unknown => selectBoard(...args),
    hasSavedPassword: (serial: string): unknown => hasSavedPassword(serial),
  }),
);

vi.mock('../services/persistentStore', () => ({
  get: async (): Promise<unknown> => undefined,
  set: async (): Promise<void> => undefined,
  del: async (): Promise<void> => undefined,
}));

const board = (serial: string): Board => ({
  id: 'id',
  name: 'name',
  type: 'Arduino Ventuno Q',
  fqbn: 'fqbn',
  connectionType: 'Network',
  protocol: 'network',
  serial,
  address: '192.168.1.10',
});

const wrapper = ({ children }: { children: ReactNode }): ReactElement => (
  <QueryClientProvider client={new QueryClient()}>
    {children}
  </QueryClientProvider>
);

const select = async (
  serial: string,
): Promise<
  ReturnType<typeof renderHook<ReturnType<typeof useBoards>, void>>
> => {
  const hook = renderHook(() => useBoards(), { wrapper });
  await act(async () => {
    await hook.result.current.selectBoard(board(serial));
  });
  return hook;
};

describe('useBoards with a saved password', () => {
  beforeEach(() => {
    selectBoard.mockReset().mockResolvedValue(undefined);
    hasSavedPassword.mockReset().mockResolvedValue(true);
    useBoardLifecycleStore.setState({ selectedConnectedBoard: undefined });
  });

  it('opens the prompt and connects only once confirmed', async () => {
    const { result } = await select('abc');

    expect(selectBoard).not.toHaveBeenCalled();
    expect(result.current.showBoardConnPswPrompt).toBe(true);
    expect(result.current.savedLogin.hasSaved).toBe(true);

    const login = { remember: true, trustedHostKey: '' };
    await act(async () => {
      await result.current.onConnPswSubmit('', login);
    });
    expect(selectBoard).toHaveBeenCalledWith('abc', '', login);
    expect(result.current.showBoardConnPswPrompt).toBe(false);
  });

  it('lets the user cancel and pick another board', async () => {
    const { result } = await select('abc');
    hasSavedPassword.mockResolvedValue(false);

    act(() => result.current.onConnPswCancel());
    expect(result.current.showBoardConnPswPrompt).toBe(false);
    await act(async () => {
      await result.current.selectBoard(board('def'));
    });

    expect(result.current.showBoardConnPswPrompt).toBe(true);
    expect(result.current.savedLogin.hasSaved).toBe(false);
    expect(selectBoard).not.toHaveBeenCalled();
  });

  it('asks for the password when none is saved', async () => {
    hasSavedPassword.mockResolvedValue(false);

    const { result } = await select('abc');

    expect(selectBoard).not.toHaveBeenCalled();
    expect(result.current.showBoardConnPswPrompt).toBe(true);
  });

  it('neither reads nor offers to save without a serial number', async () => {
    const { result } = await select('');

    expect(hasSavedPassword).not.toHaveBeenCalled();
    expect(selectBoard).not.toHaveBeenCalled();
    expect(result.current.savedLogin.canRemember).toBe(false);
  });

  it('shows both fingerprints when the host key changed', async () => {
    selectBoard.mockRejectedValue(
      new Error(
        JSON.stringify({
          code: 'HOST_KEY_CHANGED',
          savedFingerprint: 'SHA256:old',
          fingerprint: 'SHA256:new',
        }),
      ),
    );

    const { result } = await select('abc');
    await act(async () => {
      await result.current.onConnPswSubmit('', {
        remember: true,
        trustedHostKey: '',
      });
    });

    expect(result.current.showBoardConnPswPrompt).toBe(true);
    expect(result.current.savedLogin.changedHostKey).toEqual({
      savedFingerprint: 'SHA256:old',
      fingerprint: 'SHA256:new',
    });
  });
});
