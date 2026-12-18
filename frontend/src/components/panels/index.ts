import {
  brokerStatsPanelDefinition,
  buttonPanelDefinition,
  cronPanelDefinition,
  gaugePanelDefinition,
  graphPanelDefinition,
  imagePanelDefinition,
  inputPanelDefinition,
  logicPanelDefinition,
  logPanelDefinition,
  separatorPanelDefinition,
  sliderPanelDefinition,
  textPanelDefinition,
  togglePanelDefinition,
} from "./definitions";
import { registerPanel } from "./registry";

// Register all built-in panels
registerPanel(gaugePanelDefinition);
registerPanel(logPanelDefinition);
registerPanel(graphPanelDefinition);
registerPanel(brokerStatsPanelDefinition);
registerPanel(buttonPanelDefinition);
registerPanel(inputPanelDefinition);
registerPanel(cronPanelDefinition);
registerPanel(logicPanelDefinition);
registerPanel(togglePanelDefinition);
registerPanel(sliderPanelDefinition);
registerPanel(textPanelDefinition);
registerPanel(separatorPanelDefinition);
registerPanel(imagePanelDefinition);

export * from "./config";
export * from "./definitions";
export { default as PanelEmptyState } from "./PanelEmptyState";
export { default as PanelPreviewCard } from "./PanelPreviewCard";
export * from "./registry";
export * from "./types";
