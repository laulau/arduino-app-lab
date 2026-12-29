import React, { useRef } from 'react';

import {
  Button,
  ButtonSize,
  ButtonVariant,
  useI18n,
} from '../../../components-by-app/app-lab';
import { Input, InputStyle } from '../../../essential/input';
import { AppLabDialog } from '../app-lab-dialog/AppLabDialog';
import styles from './linux-credentials-dialog.module.scss';
import { linuxCredentialsDialogMessages as messages } from './messages';

export type BoardLoginOptions = {
  remember: boolean;
  // Fingerprint of a changed host key that the user accepts, or empty.
  trustedHostKey: string;
};

export type SavedLoginState = {
  // False for a board which advertises no serial number: nothing is saved.
  canRemember: boolean;
  hasSaved: boolean;
  // Tells several boards apart.
  boardLabel?: string;
  changedHostKey?: { savedFingerprint: string; fingerprint: string };
};

export type LinuxCredentialsDialogLogic = () => {
  savedLogin?: SavedLoginState;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSubmit: (password: string, login?: BoardLoginOptions) => Promise<void>;
  onCancel: () => void;
  isLoading: boolean;
  error?: string;
};

type LinuxCredentialsDialogProps = {
  logic: LinuxCredentialsDialogLogic;
};

export const LinuxCredentialsDialog: React.FC<LinuxCredentialsDialogProps> = ({
  logic,
}: LinuxCredentialsDialogProps) => {
  const { formatMessage } = useI18n();
  const {
    open,
    onOpenChange,
    onSubmit,
    onCancel,
    isLoading,
    error,
    savedLogin,
  } = logic();
  const changedHostKey = savedLogin?.changedHostKey;

  const [password, setPassword] = React.useState('');
  const passwordRef = useRef<HTMLInputElement>(null);

  const [remember, setRemember] = React.useState(false);
  const [trustNewKey, setTrustNewKey] = React.useState(false);

  React.useEffect(() => {
    if (open) {
      setRemember(!!savedLogin?.hasSaved);
      setPassword('');
      setTimeout(() => passwordRef.current?.focus(), 10);
    }
    // hasSaved is read when the dialog opens: the user's choice then stands.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  // A new key is never trusted on the strength of an earlier tick.
  React.useEffect(() => {
    setTrustNewKey(false);
  }, [open, changedHostKey?.fingerprint]);

  // An empty field stands for the saved password, never with a changed key.
  const usesSaved = !!savedLogin?.hasSaved && !changedHostKey;
  const canSubmit = changedHostKey
    ? !!password && trustNewKey
    : !!password || usesSaved;

  const handleSubmit = async (): Promise<void> => {
    if (!canSubmit) return;
    if (!savedLogin) {
      await onSubmit(password);
      return;
    }
    await onSubmit(password, {
      remember: savedLogin.canRemember && remember,
      trustedHostKey: changedHostKey?.fingerprint ?? '',
    });
  };

  return (
    <AppLabDialog
      open={open}
      title={formatMessage(messages.title)}
      closeable={!isLoading}
      classes={{
        root: styles['password-prompt'],
        content: styles['password-prompt-content'],
        body: styles['password-prompt-body'],
        footer: styles['password-prompt-footer'],
      }}
      onOpenChange={onOpenChange}
      onSubmit={handleSubmit}
      footer={
        <>
          <Button
            size={ButtonSize.Small}
            variant={ButtonVariant.Secondary}
            onClick={onCancel}
            disabled={isLoading}
          >
            {formatMessage(messages.cancel)}
          </Button>
          <Button
            size={ButtonSize.Small}
            variant={ButtonVariant.Primary}
            loading={isLoading}
            disabled={!canSubmit}
            type="submit"
          >
            {formatMessage(messages.confirm)}
          </Button>
        </>
      }
    >
      {savedLogin?.boardLabel && <p>{savedLogin.boardLabel}</p>}
      <Input
        inputStyle={InputStyle.AppLab}
        type="text"
        label={formatMessage(messages.usernameLabel)}
        value="arduino"
        disabled
        onChange={(): null => null}
      />
      <Input
        inputRef={passwordRef}
        inputStyle={InputStyle.AppLab}
        value={password}
        sensitive={true}
        onChange={(value: string): void => {
          setPassword(value);
        }}
        error={error ? new Error(error) : undefined}
        placeholder={usesSaved ? '••••••••' : ''}
        label={formatMessage(messages.passwordLabel)}
        blurOnEnter={false}
        onEnter={(): void => {
          if (canSubmit && !isLoading) {
            handleSubmit();
          }
        }}
      />
      {usesSaved && !password && (
        <p>{formatMessage(messages.savedPasswordHint)}</p>
      )}
      {changedHostKey && (
        <div className={styles['host-key-warning']} role="alert">
          <p>{formatMessage(messages.hostKeyChanged)}</p>
          <p className={styles['fingerprint']}>
            {formatMessage(messages.savedFingerprint, {
              fingerprint: changedHostKey.savedFingerprint,
            })}
          </p>
          <p className={styles['fingerprint']}>
            {formatMessage(messages.newFingerprint, {
              fingerprint: changedHostKey.fingerprint,
            })}
          </p>
          <label className={styles['option']}>
            <input
              type="checkbox"
              checked={trustNewKey}
              disabled={isLoading}
              onChange={(e): void => setTrustNewKey(e.target.checked)}
            />
            {formatMessage(messages.trustNewKey)}
          </label>
        </div>
      )}
      {savedLogin?.canRemember && (
        <label className={styles['option']}>
          <input
            type="checkbox"
            checked={remember}
            disabled={isLoading}
            onChange={(e): void => setRemember(e.target.checked)}
          />
          {formatMessage(messages.remember)}
        </label>
      )}
    </AppLabDialog>
  );
};
