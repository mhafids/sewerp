# TabList Navigation (`tablist/`)

## Daftar Isi
- [TabList](./TabList.md) — `Tabs` root provider + `TabList` scrollable container
- [Tab](./Tab.md) — `Tab` trigger (icon, badge counter, disabled)
- [TabPanel](./TabPanel.md) — `TabPanel` (lazy / keepMounted)

## Global TabList Rules
1. **MUST** patuh WAI-ARIA (`role="tablist"`, `role="tab"`, `aria-selected`, `role="tabpanel"`).
2. **MUST** aman terhadap horizontal overflow di `360px` (`overflow-x-auto no-scrollbar` pada `TabList`).
