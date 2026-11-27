import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { HashRouter } from "react-router";
import App from "./App";
import { AuthProvider } from "./auth";
import "./styles.css";

// HashRouter memakai URL seperti /#/izin/IZN-1. Cocok untuk GitHub Pages
// yang tidak bisa mengarahkan semua path ke index.html.
createRoot(document.getElementById("root")).render(
  <StrictMode>
    <HashRouter>
      <AuthProvider>
        <App />
      </AuthProvider>
    </HashRouter>
  </StrictMode>,
);
