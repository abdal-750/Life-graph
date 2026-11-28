export const GRAPH3D_HTML = `
<style>
  html, body { margin: 0; height: 100%; background: #101418; color: #e8e8e8; font: 14px system-ui, sans-serif; }
  #lg-wrap { display: flex; flex-direction: column; height: 100vh; }
  #lg-bar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; padding: 8px; background: #1b2128; }
  #lg-bar select, #lg-bar input { font: inherit; padding: 4px 6px; border-radius: 6px; border: 1px solid #3a434d; background: #101418; color: inherit; }
  #lg-search { flex: 1; min-width: 120px; }
  #lg-hidden { opacity: 0.7; white-space: nowrap; }
  #lg-graph { flex: 1; min-height: 0; position: relative; }
</style>
<div id="lg-wrap">
  <div id="lg-bar">
    <select id="lg-filter-area" aria-label="Life area"><option value="">All areas</option></select>
    <select id="lg-filter-type" aria-label="Note type"><option value="">All types</option></select>
    <input id="lg-search" type="search" placeholder="Find a note…" aria-label="Find a note">
    <span id="lg-hidden"></span>
  </div>
  <div id="lg-graph"></div>
</div>`;
