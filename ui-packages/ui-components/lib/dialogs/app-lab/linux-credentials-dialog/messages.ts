import { defineMessages } from 'react-intl';

export const linuxCredentialsDialogMessages = defineMessages({
  title: {
    id: 'linuxCredentialsDialog.title',
    defaultMessage: 'Linux credentials',
    description: 'Title of the Linux credentials dialog',
  },
  usernameLabel: {
    id: 'linuxCredentialsDialog.usernameLabel',
    defaultMessage: 'Username',
    description: 'Label for the username input field',
  },
  passwordLabel: {
    id: 'linuxCredentialsDialog.passwordLabel',
    defaultMessage: 'Password',
    description: 'Label for the password input field',
  },
  remember: {
    id: 'linuxCredentialsDialog.remember',
    defaultMessage: 'Remember password',
    description: 'Checkbox to save the board password on this computer',
  },
  savedPasswordHint: {
    id: 'linuxCredentialsDialog.savedPasswordHint',
    defaultMessage:
      'A password is saved for this board. Confirm to use it, or type another one.',
    description: 'Hint shown when a password is saved for the board',
  },
  hostKeyChanged: {
    id: 'linuxCredentialsDialog.hostKeyChanged',
    defaultMessage:
      'Warning: this board no longer has the same SSH key. Nothing was sent to it. This is expected if you reflashed the board. Otherwise another device may be posing as it: cancel.',
    description: 'Warning shown when the SSH host key of the board changed',
  },
  savedFingerprint: {
    id: 'linuxCredentialsDialog.savedFingerprint',
    defaultMessage: 'Saved key: {fingerprint}',
    description: 'Fingerprint of the saved SSH host key',
  },
  newFingerprint: {
    id: 'linuxCredentialsDialog.newFingerprint',
    defaultMessage: 'Key received: {fingerprint}',
    description: 'Fingerprint of the SSH host key the board presented',
  },
  trustNewKey: {
    id: 'linuxCredentialsDialog.trustNewKey',
    defaultMessage: 'Trust the new key and send my password',
    description: 'Checkbox to accept a changed SSH host key',
  },
  cancel: {
    id: 'linuxCredentialsDialog.cancel',
    defaultMessage: 'Cancel',
    description: 'Button to cancel the credentials dialog',
  },
  confirm: {
    id: 'linuxCredentialsDialog.confirm',
    defaultMessage: 'Confirm',
    description: 'Button to confirm and submit the credentials',
  },
});
