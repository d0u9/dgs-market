import { Component, type ReactNode } from "react";
import type { Text } from "../text/en";

interface Props {
  text: Text;
  children: ReactNode;
}

// Boundary says that its page failed where that would leave an empty screen.
// Give it a key for each page, so that opening another one starts afresh.
export class Boundary extends Component<Props, { failed: boolean }> {
  override state = { failed: false };

  static getDerivedStateFromError() {
    return { failed: true };
  }

  override render() {
    const { text, children } = this.props;
    return this.state.failed ? (
      <p role="alert" className="alarm">
        {text.broken}
      </p>
    ) : (
      children
    );
  }
}
