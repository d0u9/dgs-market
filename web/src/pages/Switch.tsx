interface Props {
  label: string;
  on: boolean;
  onToggle: () => void;
}

// Switch turns one thing on or off.
export function Switch({ label, on, onToggle }: Props) {
  return (
    <button type="button" role="switch" className="switch" aria-checked={on} onClick={onToggle}>
      {label}
    </button>
  );
}
