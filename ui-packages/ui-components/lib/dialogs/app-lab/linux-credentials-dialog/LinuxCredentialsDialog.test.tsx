import { fireEvent, render, screen } from '@testing-library/react';
import { IntlProvider } from 'react-intl';
import { describe, expect, it, vi } from 'vitest';

import {
  LinuxCredentialsDialog,
  SavedLoginState,
} from './LinuxCredentialsDialog';

const open = (savedLogin: SavedLoginState, onSubmit = vi.fn()): void => {
  render(
    <IntlProvider locale="en">
      <LinuxCredentialsDialog
        logic={() => ({
          open: true,
          onOpenChange: vi.fn(),
          onSubmit,
          onCancel: vi.fn(),
          isLoading: false,
          savedLogin,
        })}
      />
    </IntlProvider>,
  );
};

const type = (value: string): void => {
  const field = document.querySelector('input[type="password"]');
  fireEvent.change(field as Element, { target: { value } });
};

const confirm = (): HTMLElement =>
  screen.getByRole('button', { name: 'Confirm' });

describe('LinuxCredentialsDialog', () => {
  it('has no checkbox for a board without serial number', () => {
    open({ canRemember: false, hasSaved: false });

    expect(screen.queryByRole('checkbox')).toBeNull();
  });

  it('does not remember unless asked', () => {
    const onSubmit = vi.fn();
    open({ canRemember: true, hasSaved: false }, onSubmit);

    type('secret-value');
    fireEvent.click(confirm());

    expect(onSubmit).toHaveBeenCalledWith('secret-value', {
      remember: false,
      trustedHostKey: '',
    });
  });

  it('uses the saved password only once confirmed', () => {
    const onSubmit = vi.fn();
    open({ canRemember: true, hasSaved: true }, onSubmit);
    expect(onSubmit).not.toHaveBeenCalled();

    fireEvent.click(confirm());

    expect(onSubmit).toHaveBeenCalledWith('', {
      remember: true,
      trustedHostKey: '',
    });
  });

  it('sends nothing to a changed key until it is trusted', () => {
    const onSubmit = vi.fn();
    open(
      {
        canRemember: true,
        hasSaved: true,
        changedHostKey: { savedFingerprint: 'old', fingerprint: 'new' },
      },
      onSubmit,
    );

    type('secret-value');
    fireEvent.click(confirm());
    expect(onSubmit).not.toHaveBeenCalled();

    fireEvent.click(
      screen.getByRole('checkbox', { name: /Trust the new key/ }),
    );
    fireEvent.click(confirm());
    expect(onSubmit).toHaveBeenCalledWith('secret-value', {
      remember: true,
      trustedHostKey: 'new',
    });
  });
});
