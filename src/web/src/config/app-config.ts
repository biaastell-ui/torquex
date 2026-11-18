import packageJson from "../../package.json";

const currentYear = new Date().getFullYear();

export const APP_CONFIG = {
  name: "TORQUEX",
  version: packageJson.version,
  copyright: `© ${currentYear}, TORQUEX.`,
  meta: {
    title: "TORQUEX — Autonomous Pentesting Console",
    description: "LLM-driven autonomous pentesting console",
  },
};
