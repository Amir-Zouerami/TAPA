import { Upload } from 'lucide-react';

interface FilePickerProps {
  label: string;
  accept: string;
  onFile: (file: File) => void;
}

/**
 * File picker whose input is visually hidden but still focusable, so keyboard
 * users can reach it; the label draws the focus ring via `focus-within`.
 */
export function FilePicker({ label, accept, onFile }: FilePickerProps) {
  return (
    <label className="inline-flex cursor-pointer items-center gap-1.5 rounded-md border border-line bg-sunken px-3 py-2 text-muted focus-within:ring-2 focus-within:ring-accent/40 hover:border-accent">
      <Upload className="h-3.5 w-3.5" aria-hidden="true" />
      {label}
      <input
        type="file"
        accept={accept}
        onChange={(e) => {
          const file = e.target.files?.[0];

          e.target.value = '';

          if (file) onFile(file);
        }}
        className="sr-only"
      />
    </label>
  );
}
