// Page-specific behaviour that used to live in inline <script> blocks.
// Loaded after app.js; every rendered value goes through textContent.

document.addEventListener('DOMContentLoaded', function () {
    initIndexPage();
    initConfigsPagination();
    initReportsPage();
    initTestShortcuts();
});

// ----- Index page: quick stats -----
function initIndexPage() {
    if (!document.getElementById('total-configs')) return;
    api.getStats()
        .then(data => {
            setText('total-configs', data.total_configs ?? 0);
            setText('valid-configs', data.valid_configs ?? 0);
            setText('working-configs', data.working_configs ?? 0);
            setText('last-update', new Date().toLocaleString('fa-IR'));
        })
        .catch(err => console.error('Error loading stats:', err));
}

function setText(id, value) {
    const el = document.getElementById(id);
    if (el) el.textContent = String(value);
}

// ----- Configs page: pagination -----
let configsPage = 1;
const configsPerPage = 50;

function initConfigsPagination() {
    const prev = document.getElementById('prev-page');
    const next = document.getElementById('next-page');
    if (!prev || !next) return;
    prev.addEventListener('click', function () {
        if (configsPage > 1) {
            configsPage--;
            loadConfigs('', configsPerPage, (configsPage - 1) * configsPerPage);
            updateConfigsPagination();
        }
    });
    next.addEventListener('click', function () {
        configsPage++;
        loadConfigs('', configsPerPage, (configsPage - 1) * configsPerPage);
        updateConfigsPagination();
    });
}

function updateConfigsPagination() {
    setText('page-info', `صفحه ${configsPage} از 1`);
}

// ----- Reports page -----
function initReportsPage() {
    const container = document.getElementById('reports-list');
    if (!container) return;
    const closeButton = document.getElementById('report-close');
    if (closeButton) closeButton.addEventListener('click', closeReport);
    loadReports();
}

async function loadReports() {
    const container = document.getElementById('reports-list');
    try {
        const reports = await api.getReports();
        renderReports(reports);
    } catch (error) {
        console.error('Error loading reports:', error);
        if (container) container.replaceChildren(createEl('p', 'text-danger', 'خطا در بارگذاری گزارش‌ها'));
    }
}

function renderReports(reports) {
    const container = document.getElementById('reports-list');
    if (!container) return;
    container.replaceChildren();

    if (!reports || reports.length === 0) {
        container.appendChild(createEl('p', 'text-secondary', 'هیچ گزارشی یافت نشد'));
        return;
    }

    // Sort by date (newest first)
    reports.sort((a, b) => new Date(b.mod_time) - new Date(a.mod_time));

    const grid = createEl('div', 'reports-grid');
    reports.forEach(report => {
        const name = String(report.name || '');
        const date = new Date(report.mod_time).toLocaleString('fa-IR');
        const icon = name.endsWith('.md') ? '📄' : name.endsWith('.json') ? '📋' : '📁';

        const card = createEl('div', 'report-card');
        card.setAttribute('role', 'button');
        card.tabIndex = 0;
        card.addEventListener('click', () => viewReport(name));
        card.addEventListener('keydown', event => {
            if (event.key === 'Enter' || event.key === ' ') {
                event.preventDefault();
                viewReport(name);
            }
        });

        const header = createEl('div', 'report-header');
        header.appendChild(createEl('div', 'report-icon', icon));
        header.appendChild(createEl('div', 'report-name', name));
        card.appendChild(header);

        const meta = createEl('div', 'report-meta');
        meta.appendChild(createEl('span', 'report-date', date));
        meta.appendChild(createEl('span', 'report-size', formatFileSize(report.size)));
        card.appendChild(meta);

        grid.appendChild(card);
    });
    container.appendChild(grid);
}

async function viewReport(name) {
    const viewer = document.getElementById('report-viewer');
    const content = document.getElementById('viewer-content');
    const title = document.getElementById('viewer-title');
    if (!viewer || !content || !title) return;

    title.textContent = name;
    viewer.hidden = false;

    try {
        const response = await fetch(`/reports/${encodeURIComponent(name)}`);
        if (!response.ok) {
            throw new Error('Failed to load report');
        }
        const text = await response.text();

        let preClass = 'code-block';
        let body = text;
        if (name.endsWith('.md')) {
            preClass = 'markdown-content';
        } else if (name.endsWith('.json')) {
            try {
                body = JSON.stringify(JSON.parse(text), null, 2);
            } catch (e) { /* show the raw text */ }
        }
        content.replaceChildren(createEl('pre', preClass, body));
    } catch (error) {
        content.replaceChildren(createEl('p', 'text-danger', `خطا در بارگذاری گزارش: ${error.message}`));
    }
}

function closeReport() {
    const viewer = document.getElementById('report-viewer');
    if (viewer) viewer.hidden = true;
}

function formatFileSize(bytes) {
    const size = Number(bytes) || 0;
    if (size < 1024) return size + ' B';
    if (size < 1024 * 1024) return (size / 1024).toFixed(2) + ' KB';
    return (size / (1024 * 1024)).toFixed(2) + ' MB';
}

// ----- Test page: sample buttons and clear -----
const sampleConfigs = {
    vless: 'vless://test@example.com:443?type=ws&path=/vless&encryption=none',
    vmess: 'vmess://eyJ2IjogIiIsInBvcnQiOiA0NDMsImhvc3QiOiAibG9jYWxob3N0IiwiaWQiOiAiY2FiY2RlZmdoIiwibmV0IjogIm5ldCIsInNuaSIjogInRlc3QiLCAidGxzIjogInRyd2UiLCJhbHBuIjogInRlc3QifQ==',
    trojan: 'trojan://test@example.com:443'
};

function initTestShortcuts() {
    document.querySelectorAll('[data-sample]').forEach(button => {
        button.addEventListener('click', function () {
            const input = document.getElementById('config-input');
            if (!input) return;
            input.value = sampleConfigs[button.dataset.sample] || '';
            testConfig();
        });
    });

    const clearButton = document.getElementById('clear-results');
    if (clearButton) {
        clearButton.addEventListener('click', function () {
            const results = document.getElementById('test-results');
            if (results) {
                results.replaceChildren(createEl('p', 'text-secondary', 'نتایج در اینجا نمایش داده خواهد شد...'));
            }
            const input = document.getElementById('config-input');
            if (input) input.value = '';
        });
    }
}
