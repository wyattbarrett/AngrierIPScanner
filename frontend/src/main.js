import './app.css';
import { StartScan, GetLocalRange, StopScan, OpenShare } from '../wailsjs/go/main/App';
import * as runtime from '../wailsjs/runtime/runtime'; // Import Wails runtime

// DOM Elements
// DOM Elements
const startIPInput = document.getElementById('startIP');
const endIPInput = document.getElementById('endIP');
const scanBtn = document.getElementById('scanBtn');
const resultsTableBody = document.querySelector('#resultsTable tbody');
const statusText = document.getElementById('statusText');

// Initialization
window.onload = () => {
    // Determine Local Range
    GetLocalRange().then(range => {
        if (range && range.length === 2 && range[0] && range[1]) {
            startIPInput.value = range[0];
            endIPInput.value = range[1];
        }
    });

    // Load Config
    GetConfig().then(cfg => {
        if (cfg) {
            // Scanning
            if (document.getElementById('maxThreadsInput')) document.getElementById('maxThreadsInput').value = cfg.maxThreads;
            if (document.getElementById('pref-timeout')) document.getElementById('pref-timeout').value = cfg.timeoutMs;
            if (document.getElementById('pref-ping-method')) document.getElementById('pref-ping-method').value = cfg.pingMethod;
            // Ports
            if (document.getElementById('portsInput')) document.getElementById('portsInput').value = cfg.defaultPorts;
            if (document.getElementById('portConcurrencyInput')) document.getElementById('portConcurrencyInput').value = cfg.portConcurrency;
            // Display
            if (document.getElementById('pref-display-alive')) document.getElementById('pref-display-alive').checked = cfg.showAliveOnly;
            if (document.getElementById('pref-display-mac')) document.getElementById('pref-display-mac').checked = cfg.showMacVendor;
        }
    });
};

// State
let isScanning = false;

// Event Listeners
const prefsBtn = document.getElementById('prefsBtn');
const themeToggle = document.getElementById('themeToggle');
const netmaskSelect = document.getElementById('netmaskSelect');
const modeSelect = document.getElementById('modeSelect');

if (prefsBtn) prefsBtn.onclick = openPrefs;
// ... (rest of themeToggle, netmaskSelect logic)

// ...

// Preferences Modal Logic
const prefsModal = document.getElementById("prefsModal");
const closePrefsBtn = document.getElementById("closePrefsBtn");
const closePrefsX = document.getElementById("closePrefsX");
const prefsTabs = document.querySelectorAll(".prefs-nav li");
const prefsContents = document.querySelectorAll(".prefs-tab-content");

function openPrefs() {
    prefsModal.style.display = "flex";
}

function saveAndClosePrefs() {
    // Construct config object
    const cfg = {
        maxThreads: parseInt(document.getElementById('maxThreadsInput').value) || 100,
        timeoutMs: parseInt(document.getElementById('pref-timeout').value) || 2000,
        pingMethod: document.getElementById('pref-ping-method').value,
        threadDelay: 20, // Not exposed in UI yet, keep default or read if exists
        defaultPorts: document.getElementById('portsInput').value,
        portConcurrency: parseInt(document.getElementById('portConcurrencyInput').value) || 50,
        showAliveOnly: document.getElementById('pref-display-alive').checked,
        showMacVendor: document.getElementById('pref-display-mac').checked
    };

    SaveConfig(cfg).then(() => {
        prefsModal.style.display = "none";
    });
}

function closePrefs() {
    prefsModal.style.display = "none";
}

runtime.EventsOn("menu-preferences", openPrefs);
if (closePrefsBtn) closePrefsBtn.onclick = saveAndClosePrefs;
if (closePrefsX) closePrefsX.onclick = closePrefs; // X just closes without saving? Or should save? Standard is usually explicit save or auto-save. Let's keep explicit save button for save, X for cancel/close.



// (Duplicate declarations removed)


scanBtn.onclick = () => {
    if (isScanning) {
        StopScan();
        scanBtn.innerText = "Stopping...";
        return;
    }

    const start = startIPInput.value;
    const end = endIPInput.value;

    // Clear table
    resultsTableBody.innerHTML = '';

    // Set UI State
    isScanning = true;
    scanBtn.classList.add("scanning");
    scanBtn.innerText = "Stop";
    statusText.innerText = "Initializing scan...";

    // Call Go
    const ports = document.getElementById('portsInput').value;
    const maxThreads = parseInt(document.getElementById('maxThreadsInput').value) || 100;
    const portConcurrency = parseInt(document.getElementById('portConcurrencyInput').value) || 50;

    StartScan(start, end, ports, maxThreads, portConcurrency);
};

// Wails Events
runtime.EventsOn("scanStatus", (msg) => {
    statusText.innerText = msg;
});

runtime.EventsOn("scanResult", (res) => {
    const row = document.createElement('tr');

    // Helper to create cell
    const createCell = (text, className, colIndex) => {
        const td = document.createElement('td');
        if (className) td.className = className;

        // Visibility check
        const header = document.querySelector(`#resultsTable th:nth-child(${colIndex})`);
        if (header && header.style.display === 'none') {
            td.style.display = 'none';
        }

        if (typeof text === 'object' && text !== null) {
            td.appendChild(text);
        } else {
            td.innerText = text || "";
        }
        return td;
    };

    // IP (Col 1)
    const dot = document.createElement('span');
    dot.className = `dot ${res.IsUp ? 'up' : 'down'}`;
    const ipContent = document.createElement('span');
    ipContent.appendChild(dot);
    ipContent.appendChild(document.createTextNode(res.IP));
    row.appendChild(createCell(ipContent, null, 1));

    // Ping (Col 2)
    row.appendChild(createCell(res.Latency, null, 2));

    // Hostname (Col 3)
    row.appendChild(createCell(res.Hostname || "[n/a]", null, 3));

    // Ports (Col 4)
    row.appendChild(createCell(res.Ports === "" ? "[n/a]" : res.Ports, null, 4));

    // MAC (Col 5)
    row.appendChild(createCell(res.MacAddr || "[n/a]", null, 5));

    // Vendor (Col 6)
    row.appendChild(createCell(res.MacVendor || "", null, 6));

    resultsTableBody.appendChild(row);
});

runtime.EventsOn("scanComplete", () => {
    isScanning = false;
    scanBtn.classList.remove("scanning");
    scanBtn.innerText = "▶ Start";
    statusText.innerText = "Ready";
});

runtime.EventsOn("scanError", (err) => {
    alert("Error: " + err);
    isScanning = false;
    scanBtn.classList.remove("scanning");
    scanBtn.innerText = "▶ Start";
    statusText.innerText = "Error: " + err;
});

// Menu Events
runtime.EventsOn("menu-scan", () => {
    scanBtn.click();
});

runtime.EventsOn("menu-about", () => {
    alert("AngrierIPScanner v0.1\nBuilt with Go + Wails");
});

// Selection Logic
runtime.EventsOn("menu-select-alive", () => {
    selectRows(row => row.querySelector(".dot.up"));
});

runtime.EventsOn("menu-select-dead", () => {
    selectRows(row => row.querySelector(".dot.down"));
});

runtime.EventsOn("menu-select-invert", () => {
    const rows = document.querySelectorAll("#resultsTable tbody tr");
    rows.forEach(row => {
        if (row.classList.contains("selected")) {
            row.classList.remove("selected");
        } else {
            row.classList.add("selected");
        }
    });
});

function selectRows(predicate) {
    const rows = document.querySelectorAll("#resultsTable tbody tr");
    rows.forEach(row => {
        row.classList.remove("selected");
        if (predicate(row)) {
            row.classList.add("selected");
        }
    });
}

// -- EXPORT MENU --
function exportData(onlySelected) {
    const rows = Array.from(document.querySelectorAll("#resultsTable tbody tr"));
    let csvContent = "data:text/csv;charset=utf-8,IP,Ping,Hostname,Ports,MAC,Vendor\n";

    rows.forEach(row => {
        if (onlySelected && !row.classList.contains("selected")) return;

        const cols = Array.from(row.querySelectorAll("td")).map(td => {
            // Only export visible text, straightforward
            return `"${td.innerText}"`;
        });
        csvContent += cols.join(",") + "\n";
    });

    const encodedUri = encodeURI(csvContent);
    const link = document.createElement("a");
    link.setAttribute("href", encodedUri);
    link.setAttribute("download", "scan_results.csv");
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
}

runtime.EventsOn("menu-export-all", () => exportData(false));
runtime.EventsOn("menu-export-selection", () => exportData(true));

// -- GOTO MENU --
runtime.EventsOn("menu-goto-next", () => {
    const rows = Array.from(document.querySelectorAll("#resultsTable tbody tr"));
    // Simple implementation: find first one after current selection or from top
    // Since we don't track "current cursor", let's just find the first .dot.up that ISN'T selected, or just the first one?
    // "Next" implies state. Let's just find matches.
    // If multiple selected, find next after last selected?
    // Let's just scroll to the first 'up' host for now.
    const target = rows.find(r => r.querySelector(".dot.up"));
    if (target) {
        target.scrollIntoView({ behavior: "smooth", block: "center" });
        target.classList.add("selected"); // Highlight it
    }
});
// Need more state for true Prev/Next, but this proves menu connect.

// -- COMMANDS MENU --
function getSelectedIP() {
    const sel = document.querySelector("#resultsTable tbody tr.selected");
    if (!sel) return null;
    return sel.children[0].innerText; // IP is col 0 (technically col 1 in CSS)
}

runtime.EventsOn("menu-cmd-web", () => {
    const ip = getSelectedIP();
    if (ip) runtime.BrowserOpenURL(`http://${ip}`);
    else alert("Please select a host first.");
});

runtime.EventsOn("menu-cmd-share", () => {
    const ip = getSelectedIP();
    if (ip) OpenShare(ip);
    else alert("Please select a host first.");
});


// Modal Logic
const columnsBtn = document.getElementById("columnsBtn");
const columnsModal = document.getElementById("columnsModal");
const closeModalBtn = document.getElementById("closeModalBtn");
const closeModalX = document.getElementById("closeModalX");

function openModal() {
    columnsModal.style.display = "flex";
}

function closeModal() {
    columnsModal.style.display = "none";
}

// Column Visibility Logic
function applyColumnVisibility() {
    const checkboxes = document.querySelectorAll(".columns-grid input[type='checkbox']");
    const tableHeaders = document.querySelectorAll("#resultsTable th");
    const tableRows = document.querySelectorAll("#resultsTable tbody tr");

    checkboxes.forEach((cb, index) => {
        // Safety check
        if (index >= tableHeaders.length) return;

        const displayStyle = cb.checked ? "" : "none";

        // Hide Header
        tableHeaders[index].style.display = displayStyle;

        // Hide Cells in existing rows
        tableRows.forEach(row => {
            const cell = row.children[index];
            if (cell) cell.style.display = displayStyle;
        });
    });
    closeModal();
}

if (columnsBtn) columnsBtn.onclick = openModal;
if (closeModalBtn) closeModalBtn.onclick = applyColumnVisibility;
if (closeModalX) closeModalX.onclick = closeModal;


// (Duplicate Preferences Modal logic removed)


// Tab Switching
prefsTabs.forEach(tab => {
    tab.onclick = () => {
        // Remove active class from all
        prefsTabs.forEach(t => t.classList.remove("active"));
        prefsContents.forEach(c => c.style.display = "none");

        // Add active to current
        tab.classList.add("active");

        // Show content
        const targetId = tab.dataset.tab;
        const targetContent = document.getElementById(`tab-${targetId}`);
        if (targetContent) {
            targetContent.style.display = "block";
        }
    };
});

// Close on outside click
window.onclick = (event) => {
    if (event.target == columnsModal) {
        closeModal();
    }
    if (event.target == prefsModal) {
        closePrefs();
    }
    if (event.target == findModal) {
        findModal.style.display = "none";
    }
    if (event.target == customScanModal) {
        customScanModal.style.display = "none";
    }
};

// -- FIND MENU --
const findModal = document.getElementById("findModal");
const closeFindX = document.getElementById("closeFindX");
const findInput = document.getElementById("findInput");
const findBtn = document.getElementById("findBtn");

runtime.EventsOn("menu-find", () => {
    findModal.style.display = "flex";
    findInput.focus();
});

if (closeFindX) closeFindX.onclick = () => findModal.style.display = "none";

findBtn.onclick = findNext;
findInput.addEventListener("keydown", (e) => {
    if (e.key === "Enter") findNext();
});

function findNext() {
    const query = findInput.value.toLowerCase();
    if (!query) return;

    const rows = Array.from(document.querySelectorAll("#resultsTable tbody tr"));
    // Find next row containing query after current selection
    let startIndex = -1;
    const selected = document.querySelector("#resultsTable tbody tr.selected");
    if (selected) {
        startIndex = rows.indexOf(selected);
    }

    let foundIndex = -1;
    // Search after current
    for (let i = startIndex + 1; i < rows.length; i++) {
        if (rows[i].innerText.toLowerCase().includes(query)) {
            foundIndex = i;
            break;
        }
    }
    // Loop around
    if (foundIndex === -1) {
        for (let i = 0; i <= startIndex; i++) {
            if (rows[i].innerText.toLowerCase().includes(query)) {
                foundIndex = i;
                break;
            }
        }
    }

    if (foundIndex !== -1) {
        const target = rows[foundIndex];
        rows.forEach(r => r.classList.remove("selected"));
        target.classList.add("selected");
        target.scrollIntoView({ behavior: "smooth", block: "center" });
    } else {
        alert("Not found");
    }
}

// -- PING & CUSTOM COMMAND --
import { RunPing, RunCommand } from '../wailsjs/go/main/App';

runtime.EventsOn("menu-cmd-ping", () => {
    const ip = getSelectedIP();
    if (ip) RunPing(ip);
    else alert("Please select a host first.");
});

const customScanModal = document.getElementById("customScanModal");
const closeCustomX = document.getElementById("closeCustomX");
const customCmdInput = document.getElementById("customCmdInput");
const runCustomBtn = document.getElementById("runCustomBtn");

runtime.EventsOn("menu-cmd-custom", () => {
    customScanModal.style.display = "flex";
    customCmdInput.focus();
});

if (closeCustomX) closeCustomX.onclick = () => customScanModal.style.display = "none";

runCustomBtn.onclick = () => {
    const ip = getSelectedIP();
    if (!ip) {
        alert("Please select a host first.");
        return;
    }
    const cmdTemplate = customCmdInput.value;
    if (!cmdTemplate) return;

    // We can do substitution here or backend. Request says "allows users to input a shell command using %h"
    // To match backend signature, let's pass both or replace here.
    // Let's replace here for simplicity unless security is a concern (it's a local app).
    const finalCmd = cmdTemplate.replace(/%h/g, ip);

    // Call backend
    RunCommand(finalCmd);
    customScanModal.style.display = "none";
};

