import { createKeepSync } from "@d0u9/keepsync";
import settings from "@d0u9/keepsync/settings/default.json";
import { createRoot } from "react-dom/client";
import { App } from "./App";

const root = document.getElementById("root");
if (!root) throw new Error("index.html has no #root");
const sync = createKeepSync({ url: "/sync", settings: () => settings });
sync.start();
createRoot(root).render(<App sync={sync} />);
