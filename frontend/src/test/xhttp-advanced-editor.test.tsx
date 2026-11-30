import { describe, expect, it, vi } from 'vitest';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { FormProvider, useForm } from 'react-hook-form';

import { XhttpDownloadForm } from '@/lib/xray/forms/transport/XhttpDownloadForm';
import { AdvancedAllEditor, AdvancedSliceEditor } from '@/pages/inbounds/form/advanced-editors';

vi.mock('@/components/form', () => ({
  JsonEditor: ({ value, onChange }: { value: string; onChange: (next: string) => void }) => (
    <textarea
      aria-label="Advanced inbound JSON"
      value={value}
      onChange={(event) => onChange(event.target.value)}
    />
  ),
}));

async function flushFormEffects() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
}

function editor(): HTMLTextAreaElement {
  return screen.getByRole('textbox', { name: 'Advanced inbound JSON' }) as HTMLTextAreaElement;
}

function XhttpHarness({ slice }: { slice: boolean }) {
  const methods = useForm({ defaultValues: { streamSettings: { network: 'xhttp' } } });
  return (
    <FormProvider {...methods}>
      {slice ? (
        <AdvancedSliceEditor path="streamSettings" wrapKey="streamSettings" />
      ) : (
        <AdvancedAllEditor streamEnabled sniffingEnabled={false} />
      )}
      <XhttpDownloadForm mode="packet-up" />
    </FormProvider>
  );
}

it.each([
  [true, true],
  [true, false],
  [false, true],
  [false, false],
])('edits pasted XMUX and download settings (slice=%s, wrapped=%s)', async (slice, wrapped) => {
  render(<XhttpHarness slice={slice} />);
  const json = editor();
  const pasted = JSON.parse(json.value);
  const tuning = {
    futureOption: { strategy: 'keep' },
    xmux: { maxConnections: 9 },
    downloadSettings: { network: 'xhttp', address: 'old.example', port: 443 },
  };
  pasted.streamSettings = {
    network: 'xhttp',
    xhttpSettings: { path: '/up', ...(wrapped ? { extra: tuning } : tuning) },
  };
  fireEvent.change(json, { target: { value: JSON.stringify(pasted) } });
  expect(screen.getByRole('switch').getAttribute('aria-checked')).toBe('true');
  fireEvent.change(screen.getByDisplayValue('old.example'), { target: { value: 'new.example' } });
  await flushFormEffects();
  const saved = JSON.parse(json.value).streamSettings.xhttpSettings;
  expect(saved).toMatchObject({
    path: '/up',
    futureOption: { strategy: 'keep' },
    xmux: { maxConnections: 9 },
    enableXmux: true,
    downloadSettings: { address: 'new.example' },
  });
  expect(saved).not.toHaveProperty('extra');
});
