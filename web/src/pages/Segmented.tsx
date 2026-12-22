interface Props<T extends string> {
  options: readonly T[];
  value: T;
  onPick: (v: T) => void;
  label: (v: T) => string;
  className?: string;
}

// Segmented picks one of a few options, all in sight.
export function Segmented<T extends string>(props: Props<T>) {
  const { options, value, onPick, label, className = "" } = props;
  return (
    <div className={`segmented ${className}`}>
      {options.map((o) => (
        <button
          key={o}
          type="button"
          className={o === value ? "on" : ""}
          aria-pressed={o === value}
          onClick={() => onPick(o)}
        >
          {label(o)}
        </button>
      ))}
    </div>
  );
}
