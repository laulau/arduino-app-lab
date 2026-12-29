import {
  Board,
  BoardLoginOptions,
  HwList,
  HwStatus,
  KeyboardLayout,
} from '@cloud-editor-mono/ui-components/lib/components-by-app/app-lab';

export interface BoardService {
  isBoard(): Promise<boolean>;
  getBoards(): Promise<Board[]>;
  // With no password, the saved one is used (network boards only).
  selectBoard(
    boardId: string,
    password?: string,
    login?: BoardLoginOptions,
  ): Promise<void>;
  hasSavedPassword(boardId: string): Promise<boolean>;
  getBoardName(): Promise<string>;
  setBoardName(boardName: string): Promise<void>;
  getKeyboardLayout(): Promise<string>;
  listKeyboardLayouts(): Promise<KeyboardLayout[]>;
  setKeyboardLayout(layoutId: string): Promise<void>;
  isUserPasswordSet(): Promise<boolean>;
  setUserPassword(password: string): Promise<void>;
  getOSImageVersion(): Promise<string>;
  boardNeedsImageUpdate(): Promise<boolean>;
  openBoardTerminal(): Promise<void>;
  isNetworkModeEnabled(): Promise<boolean>;
  setNetworkMode(enabled: boolean, password: string): Promise<boolean>;
  getKernelVersion(): Promise<string>;
  getLinuxDistribution(): Promise<string>;
  isHwSupported(): Promise<boolean>;
  getHwList(): Promise<HwList>;
  getHwStatus(): Promise<HwStatus>;
  setHwStatus(status: HwStatus, password: string): Promise<void>;
  rebootBoard(password: string): Promise<void>;
}
