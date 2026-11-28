import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import { MCPSetup } from "./MCPSetup";

vi.mock("./api", () => ({ apiOrigin: "https://api.example.test" }));
afterEach(cleanup);

it("downloads the contract-result bridge for either host and leaves registration changes to the user", () => {
  render(<MCPSetup />);
  const chooser = screen.getByRole("combobox", { hidden: true });
  for (const [host, asset] of [
    ["linux", "kurier-mcp-linux-x64"],
    ["windows", "kurier-mcp-windows-x64.exe"],
  ]) {
    fireEvent.change(chooser, { target: { value: host } });
    const command =
      screen.getByText(/releases\/download\/mcp-v1\.1\.0\//).textContent ?? "";
    expect(command).toContain(`/releases/download/mcp-v1.1.0/${asset}`);
    expect(command).toContain("/releases/tags/mcp-v1.1.0");
    expect(command).toContain(
      "setup codex --api-origin 'https://api.example.test'",
    );
    expect(command).not.toContain("codex mcp remove");
  }
});
