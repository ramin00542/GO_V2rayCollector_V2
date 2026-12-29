// V2ray Collector Web App JavaScript
//
// Authentication uses the browser's HTTP Basic prompt (the token is the
// password) or an explicit Authorization header. Tokens are never read from
// the URL and never stored in localStorage.

(function () {
    // Drop tokens that older builds kept in localStorage.
    try { localStorage.removeItem('v2c_token'); } catch (e) { /* storage unavailable */ }
})();

// createEl builds a DOM node safely: text always goes through textContent so
// server-provided strings are never parsed as HTML.
function createEl(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
}

// csrfToken returns the double-submit token the server sets on page loads.
function csrfToken() {
    const match = document.cookie.match(/(?:^|;\s*)v2c_csrf=([^;]+)/);
    return match ? decodeURIComponent(match[1]) : '';
}

// Utility functions
const utility = {
    // Format numbers with commas
    formatNumber(num) {
        if (num === null || num === undefined) return '0';
        return num.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ",");
    },
    
    // Format date
    formatDate(dateString) {
        if (!dateString) return '-';
        const date = new Date(dateString);
        if (isNaN(date.getTime())) return '-';
        return date.toLocaleString('fa-IR', {
            year: 'numeric',
            month: 'long',
            day: 'numeric',
            hour: '2-digit',
            minute: '2-digit'
        });
    },
    
    // Format duration
    formatDuration(seconds) {
        if (!seconds) return '-';
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        const secs = seconds % 60;
        return `${hours}h ${minutes}m ${secs}s`;
    },
    
    // Truncate text
    truncate(text, length = 50) {
        if (!text) return '-';
        const value = String(text);
        if (value.length <= length) return value;
        return value.substring(0, length) + '...';
    },
    
    // Copy to clipboard
    copyToClipboard(text) {
        navigator.clipboard.writeText(String(text)).then(() => {
            this.showToast('کپی شد!', 'success');
        }).catch(err => {
            this.showToast('خطا در کپی', 'error');
        });
    },
    
    // Show toast notification
    showToast(message, type = 'info') {
        const allowed = ['success', 'warning', 'danger', 'error', 'info'];
        const kind = allowed.includes(type) ? type : 'info';
        const toast = createEl('div', `toast toast-${kind}`);
        toast.appendChild(createEl('span', '', message));
        const close = createEl('button', '', '×');
        close.type = 'button';
        close.setAttribute('aria-label', 'بستن');
        close.addEventListener('click', () => toast.remove());
        toast.appendChild(close);
        document.body.appendChild(toast);
        
        setTimeout(() => {
            toast.remove();
        }, 3000);
    },
    
    // Debounce function
    debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }
};

// API functions
const api = {
    // Base URL
    baseUrl: '',
    
    // Set base URL
    setBaseUrl(url) {
        this.baseUrl = url;
    },
    
    // Fetch with error handling
    async fetch(url) {
        const response = await fetch(url);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        return response.json();
    },
    
    // Get stats
    async getStats() {
        return this.fetch('/api/stats');
    },
    
    // Get configs
    async getConfigs(protocol = '', limit = 100, offset = 0) {
        const params = new URLSearchParams({
            protocol,
            limit,
            offset
        });
        return this.fetch(`/api/configs?${params}`);
    },
    
    // Get config details
    async getConfig(fingerprint) {
        return this.fetch(`/api/configs/${encodeURIComponent(fingerprint)}`);
    },
    
    // Get sites
    async getSites() {
        return this.fetch('/api/sites');
    },
    
    // Get reports
    async getReports() {
        return this.fetch('/api/reports');
    },

    // Headers for state-changing requests: JSON body plus the CSRF token.
    postHeaders() {
        return {
            'Content-Type': 'application/json',
            'X-CSRF-Token': csrfToken()
        };
    },
    
    // Test config
    async testConfig(config) {
        const response = await fetch('/api/test', {
            method: 'POST',
            headers: this.postHeaders(),
            body: JSON.stringify({ config })
        });
        if (!response.ok) {
            let message = `HTTP error! status: ${response.status}`;
            try {
                const payload = await response.json();
                if (payload && payload.error) message = payload.error;
            } catch (e) { /* keep the generic message */ }
            throw new Error(message);
        }
        return response.json();
    }
};

// Initialize the app
document.addEventListener('DOMContentLoaded', function() {
    // Set base URL for API
    api.setBaseUrl('');
    
    // Initialize all components
    initDashboard();
    initConfigsPage();
    initTestPage();
    
    // Add global error handler
    window.addEventListener('error', function(event) {
        console.error('Error:', event.error);
        utility.showToast('خطایی رخ داد', 'error');
    });
});

// Dashboard page initialization
function initDashboard() {
    const dashboardPage = document.querySelector('.dashboard-page');
    if (!dashboardPage) return;
    
    // Load and display stats
    loadDashboardStats();
    
    // Load and display recent activity
    loadRecentActivity();
    
    // Load and display charts
    loadCharts();
}

// Load dashboard stats
async function loadDashboardStats() {
    try {
        const stats = await api.getStats();
        
        // Update stat cards
        const statCards = document.querySelectorAll('.dashboard .stat-card');
        if (statCards.length > 0) {
            statCards[0].querySelector('.stat-value').textContent = utility.formatNumber(stats.total_configs || 0);
            statCards[1].querySelector('.stat-value').textContent = utility.formatNumber(stats.valid_configs || 0);
            statCards[2].querySelector('.stat-value').textContent = utility.formatNumber(stats.working_configs || 0);
            statCards[3].querySelector('.stat-value').textContent = utility.formatNumber(stats.test_success_rate || 0) + '%';
        }
        
        // Update other elements
        const elements = {
            '.total-configs': stats.total_configs || 0,
            '.valid-configs': stats.valid_configs || 0,
            '.working-configs': stats.working_configs || 0,
            '.test-success-rate': (stats.test_success_rate || 0) + '%'
        };
        
        for (const [selector, value] of Object.entries(elements)) {
            const el = document.querySelector(selector);
            if (el) el.textContent = utility.formatNumber(value);
        }
        
    } catch (error) {
        console.error('Error loading stats:', error);
        utility.showToast('خطا در بارگذاری آمار', 'error');
    }
}

// Load recent activity
async function loadRecentActivity() {
    try {
        const reports = await api.getReports();
        const activityContainer = document.querySelector('.recent-activity');
        if (!activityContainer) return;
        activityContainer.replaceChildren();
        
        if (!reports || reports.length === 0) {
            activityContainer.appendChild(createEl('p', '', 'هیچ فعالیت اخیری یافت نشد'));
            return;
        }
        
        // Sort by date (newest first)
        reports.sort((a, b) => new Date(b.mod_time) - new Date(a.mod_time));
        
        // Take first 5
        const recentReports = reports.slice(0, 5);
        
        const list = createEl('ul');
        recentReports.forEach(report => {
            const item = createEl('li');
            item.appendChild(createEl('span', 'activity-date', utility.formatDate(report.mod_time)));
            item.appendChild(createEl('span', 'activity-name', utility.truncate(report.name, 30)));
            list.appendChild(item);
        });
        
        activityContainer.appendChild(list);
        
    } catch (error) {
        console.error('Error loading recent activity:', error);
    }
}

// Load charts
async function loadCharts() {
    try {
        const stats = await api.getStats();
        
        // Protocol distribution chart
        if (stats.protocol_distribution) {
            renderProtocolChart(stats.protocol_distribution);
        }
        
        // Site accessibility chart
        if (stats.site_accessibility) {
            renderSiteChart(stats.site_accessibility);
        }
        
    } catch (error) {
        console.error('Error loading charts:', error);
    }
}

// Render protocol distribution chart
function renderProtocolChart(data) {
    const container = document.getElementById('protocol-chart');
    if (!container) return;
    
    // Simple bar chart
    const chart = createEl('div', 'chart');
    const counts = Object.values(data).map(value => Number(value) || 0);
    const max = Math.max(1, ...counts);
    
    for (const [protocol, count] of Object.entries(data)) {
        const numeric = Number(count) || 0;
        const percentage = Math.max(0, Math.min(100, (numeric / max) * 100));
        const bar = createEl('div', 'chart-bar');
        bar.appendChild(createEl('div', 'chart-label', protocol));
        const fill = createEl('div', 'chart-bar-fill');
        fill.style.width = `${percentage}%`;
        fill.appendChild(createEl('span', 'chart-value', utility.formatNumber(numeric)));
        bar.appendChild(fill);
        chart.appendChild(bar);
    }
    container.replaceChildren(chart);
}

// Render site accessibility chart
function renderSiteChart(data) {
    const container = document.getElementById('site-chart');
    if (!container) return;
    
    // Simple table chart
    const table = createEl('table', 'chart-table');
    const head = document.createElement('thead');
    const headRow = document.createElement('tr');
    ['سایت', 'دسترسی', 'موفقیت'].forEach(label => headRow.appendChild(createEl('th', '', label)));
    head.appendChild(headRow);
    table.appendChild(head);
    
    const body = document.createElement('tbody');
    for (const [site, info] of Object.entries(data)) {
        const tested = Number(info.tested) || 0;
        const success = Number(info.success) || 0;
        const successRate = Math.max(0, Math.min(100, (success / (tested || 1)) * 100));
        const row = document.createElement('tr');
        row.appendChild(createEl('td', '', site));
        row.appendChild(createEl('td', '', utility.formatNumber(tested)));
        const rateCell = document.createElement('td');
        const progress = createEl('div', 'progress-bar');
        const fill = createEl('div', 'progress-fill');
        fill.style.width = `${successRate}%`;
        fill.textContent = `${successRate.toFixed(1)}%`;
        progress.appendChild(fill);
        rateCell.appendChild(progress);
        row.appendChild(rateCell);
        body.appendChild(row);
    }
    table.appendChild(body);
    container.replaceChildren(table);
}

// Configs page initialization
function initConfigsPage() {
    const configsPage = document.querySelector('.configs-page');
    if (!configsPage) return;
    
    // Load configs
    loadConfigs();
    
    // Setup filters
    setupConfigFilters();
    
    // Setup search
    setupConfigSearch();
}

// Load configs
async function loadConfigs(protocol = '', limit = 100, offset = 0) {
    try {
        const configs = await api.getConfigs(protocol, limit, offset);
        renderConfigs(configs);
    } catch (error) {
        console.error('Error loading configs:', error);
        utility.showToast('خطا در بارگذاری کانفیگ‌ها', 'error');
    }
}

// Render configs
function renderConfigs(configs) {
    const container = document.querySelector('.configs-table tbody');
    if (!container) return;
    container.replaceChildren();
    
    if (!configs || configs.length === 0) {
        const row = document.createElement('tr');
        const cell = createEl('td', 'text-center', 'هیچ کانفیگی یافت نشد');
        cell.colSpan = 5;
        row.appendChild(cell);
        container.appendChild(row);
        return;
    }
    
    const fragment = document.createDocumentFragment();
    configs.forEach(config => {
        const row = document.createElement('tr');
        row.appendChild(createEl('td', '', utility.truncate(config.value, 40)));
        
        const protocolCell = document.createElement('td');
        protocolCell.appendChild(createEl('span', 'badge badge-info', config.protocol));
        row.appendChild(protocolCell);
        
        row.appendChild(createEl('td', '', utility.formatDate(config.first_seen)));
        row.appendChild(createEl('td', '', utility.formatDate(config.last_seen)));
        
        const actionsCell = document.createElement('td');
        const copyButton = createEl('button', 'btn btn-small', 'کپی');
        copyButton.type = 'button';
        copyButton.addEventListener('click', () => utility.copyToClipboard(config.value || ''));
        const detailsLink = createEl('a', 'btn btn-small btn-secondary', 'جزئیات');
        detailsLink.href = `/configs/${encodeURIComponent(config.fingerprint || '')}`;
        actionsCell.append(copyButton, detailsLink);
        row.appendChild(actionsCell);
        
        fragment.appendChild(row);
    });
    container.appendChild(fragment);
}

// Setup config filters
function setupConfigFilters() {
    const protocolSelect = document.getElementById('protocol-filter');
    if (!protocolSelect) return;
    
    protocolSelect.addEventListener('change', function() {
        loadConfigs(this.value, 100, 0);
    });
}

// Setup config search
function setupConfigSearch() {
    const searchInput = document.getElementById('config-search');
    if (!searchInput) return;
    
    const debouncedSearch = utility.debounce(function() {
        // Filter configs based on search
        const searchTerm = this.value.toLowerCase();
        const rows = document.querySelectorAll('.configs-table tbody tr');
        
        rows.forEach(row => {
            const text = row.textContent.toLowerCase();
            row.hidden = !text.includes(searchTerm);
        });
    }, 300);
    
    searchInput.addEventListener('input', debouncedSearch);
}

// Test page initialization
function initTestPage() {
    const testPage = document.querySelector('.test-page');
    if (!testPage) return;
    
    // Setup test form
    const testForm = document.getElementById('test-form');
    if (testForm) {
        testForm.addEventListener('submit', function(e) {
            e.preventDefault();
            testConfig();
        });
    }
    
    // Load sites for dropdown
    loadSites();
}

// Test config
async function testConfig() {
    const configInput = document.getElementById('config-input');
    const resultsContainer = document.getElementById('test-results');
    const loadingIndicator = document.getElementById('test-loading');
    
    if (!configInput || !resultsContainer) return;
    
    const config = configInput.value.trim();
    if (!config) {
        utility.showToast('لطفاً کانفیگ را وارد کنید', 'warning');
        return;
    }
    
    // Show loading
    if (loadingIndicator) loadingIndicator.hidden = false;
    resultsContainer.replaceChildren();
    
    try {
        const result = await api.testConfig(config);
        renderTestResults(result);
    } catch (error) {
        console.error('Error testing config:', error);
        utility.showToast('خطا در تست کانفیگ', 'error');
        resultsContainer.appendChild(createEl('p', 'text-danger', 'خطا در تست کانفیگ'));
    } finally {
        if (loadingIndicator) loadingIndicator.hidden = true;
    }
}

// Render test results
function renderTestResults(result) {
    const container = document.getElementById('test-results');
    if (!container) return;
    container.replaceChildren();
    
    if (!result || !result.site_results) {
        container.appendChild(createEl('p', '', 'هیچ نتیجه‌ای یافت نشد'));
        return;
    }
    
    const wrapper = createEl('div', 'test-results');
    
    const configLine = document.createElement('p');
    configLine.appendChild(createEl('strong', '', 'کانفیگ:'));
    configLine.appendChild(document.createTextNode(' ' + utility.truncate(result.config, 50)));
    wrapper.appendChild(configLine);
    
    const validLine = document.createElement('p');
    validLine.appendChild(createEl('strong', '', 'معتبر:'));
    validLine.appendChild(document.createTextNode(result.valid ? ' ✅ بله' : ' ❌ خیر'));
    wrapper.appendChild(validLine);
    
    if (result.error) {
        const errorLine = document.createElement('p');
        errorLine.className = 'text-danger';
        errorLine.appendChild(createEl('strong', '', 'خطا:'));
        errorLine.appendChild(document.createTextNode(' ' + String(result.error)));
        wrapper.appendChild(errorLine);
    } else {
        wrapper.appendChild(createEl('p', '', 'نتایج تست سایت‌ها:'));
        
        const table = createEl('table', 'test-results-table');
        const head = document.createElement('thead');
        const headRow = document.createElement('tr');
        ['سایت', 'وضعیت', 'تاخیر'].forEach(label => headRow.appendChild(createEl('th', '', label)));
        head.appendChild(headRow);
        table.appendChild(head);
        
        const body = document.createElement('tbody');
        for (const [site, info] of Object.entries(result.site_results)) {
            const status = info.success ? '✅ موفق' : '❌ ناموفق';
            const latency = info.latency ? `${Math.round(info.latency / 1000000)}ms` : '-';
            const row = document.createElement('tr');
            row.appendChild(createEl('td', '', site));
            row.appendChild(createEl('td', '', status));
            row.appendChild(createEl('td', '', latency));
            body.appendChild(row);
        }
        table.appendChild(body);
        wrapper.appendChild(table);
        
        const totalLine = document.createElement('p');
        totalLine.appendChild(createEl('strong', '', 'موفقیت:'));
        totalLine.appendChild(document.createTextNode(` ${result.total_success || 0}/${result.total_tested || 0} سایت`));
        wrapper.appendChild(totalLine);
    }
    
    container.appendChild(wrapper);
}

// Load sites for dropdown
async function loadSites() {
    try {
        const sites = await api.getSites();
        const select = document.getElementById('site-select');
        if (!select) return;
        
        sites.forEach(site => {
            const option = document.createElement('option');
            option.value = site.url;
            option.textContent = site.name;
            select.appendChild(option);
        });
    } catch (error) {
        console.error('Error loading sites:', error);
    }
}
