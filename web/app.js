// 虚构货币与物价体系生成器 — 前端交互逻辑
// 单一职责：每个函数只负责一项渲染或网络请求

const API = '/api/v1';
const TOKEN_KEY = 'cg_token';
const USER_KEY = 'cg_user';

// ---------- 工具函数 ----------
function getToken() { return localStorage.getItem(TOKEN_KEY) || ''; }
function setToken(t) { localStorage.setItem(TOKEN_KEY, t); }
function clearToken() { localStorage.removeItem(TOKEN_KEY); localStorage.removeItem(USER_KEY); }
function getUser() {
    try { return JSON.parse(localStorage.getItem(USER_KEY) || '{}'); } catch (e) { return {}; }
}
function setUser(u) { localStorage.setItem(USER_KEY, JSON.stringify(u)); }

async function request(path, options = {}) {
    const headers = { 'Content-Type': 'application/json' };
    const token = getToken();
    if (token) headers['Authorization'] = 'Bearer ' + token;
    const resp = await fetch(API + path, { ...options, headers: { ...headers, ...(options.headers || {}) } });
    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
        throw new Error(data.error || ('请求失败: ' + resp.status));
    }
    return data;
}

function showView(id) {
    ['authView', 'listView', 'newView', 'detailView'].forEach(v => {
        document.getElementById(v).classList.toggle('hidden', v !== id);
    });
}

function toast(msg) {
    const el = document.getElementById('toast');
    el.textContent = msg;
    el.classList.remove('hidden');
    clearTimeout(el._t);
    el._t = setTimeout(() => el.classList.add('hidden'), 2200);
}

function civLabel(c) {
    return {
        medieval_fantasy: '中世纪奇幻',
        steampunk: '蒸汽朋克',
        cyberpunk: '赛博朋克',
        space_colony: '太空殖民',
        wasteland: '废土'
    }[c] || c;
}

function escapeHtml(s) {
    if (s == null) return '';
    return String(s).replace(/[&<>"']/g, c => ({
        '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    }[c]));
}

// ---------- 登录/注册 ----------
function initAuthTabs() {
    const tabLogin = document.getElementById('tabLogin');
    const tabRegister = document.getElementById('tabRegister');
    const loginForm = document.getElementById('loginForm');
    const registerForm = document.getElementById('registerForm');

    function switchTo(tab) {
        const isLogin = tab === 'login';
        tabLogin.classList.toggle('border-amber-500', isLogin);
        tabLogin.classList.toggle('border-transparent', !isLogin);
        tabLogin.classList.toggle('text-stone-500', !isLogin);
        tabRegister.classList.toggle('border-amber-500', !isLogin);
        tabRegister.classList.toggle('border-transparent', isLogin);
        tabRegister.classList.toggle('text-stone-500', isLogin);
        loginForm.classList.toggle('hidden', !isLogin);
        registerForm.classList.toggle('hidden', isLogin);
    }
    tabLogin.onclick = () => switchTo('login');
    tabRegister.onclick = () => switchTo('register');

    loginForm.onsubmit = async (e) => {
        e.preventDefault();
        const msg = document.getElementById('authMsg');
        msg.textContent = '';
        const fd = new FormData(loginForm);
        try {
            const data = await request('/auth/login', {
                method: 'POST',
                body: JSON.stringify({ account: fd.get('account'), password: fd.get('password') })
            });
            onAuthSuccess(data);
        } catch (err) {
            msg.textContent = err.message;
        }
    };

    registerForm.onsubmit = async (e) => {
        e.preventDefault();
        const msg = document.getElementById('authMsg');
        msg.textContent = '';
        const fd = new FormData(registerForm);
        try {
            const data = await request('/auth/register', {
                method: 'POST',
                body: JSON.stringify({
                    username: fd.get('username'),
                    email: fd.get('email'),
                    password: fd.get('password')
                })
            });
            onAuthSuccess(data);
        } catch (err) {
            msg.textContent = err.message;
        }
    };
}

function onAuthSuccess(data) {
    setToken(data.token);
    setUser(data.user);
    updateNav();
    showView('listView');
    loadSystems();
    toast('欢迎，' + (data.user.username || '旅行者'));
}

function updateNav() {
    const user = getUser();
    const logged = !!user.id;
    document.getElementById('navUser').classList.toggle('hidden', !logged);
    document.getElementById('navListBtn').classList.toggle('hidden', !logged);
    document.getElementById('navNewBtn').classList.toggle('hidden', !logged);
    document.getElementById('navLogoutBtn').classList.toggle('hidden', !logged);
    if (logged) document.getElementById('navUser').textContent = user.username + '（' + (user.role || 'user') + '）';
}

// ---------- 体系列表 ----------
async function loadSystems() {
    const list = document.getElementById('systemList');
    const empty = document.getElementById('listEmpty');
    list.innerHTML = '';
    try {
        const data = await request('/systems?page=1&size=50');
        const items = data.items || [];
        empty.classList.toggle('hidden', items.length > 0);
        items.forEach(s => {
            const card = document.createElement('div');
            card.className = 'bg-white rounded-lg shadow p-4 hover:shadow-md cursor-pointer transition';
            card.innerHTML = `
                <div class="flex justify-between items-start">
                    <div>
                        <h3 class="font-semibold text-lg">${escapeHtml(s.name)}</h3>
                        <p class="text-sm text-stone-500">${civLabel(s.civilization)} · ${s.base_unit} · ${s.radix}进制</p>
                    </div>
                    <span class="text-xs text-stone-400">#${s.id}</span>
                </div>
                <p class="text-sm text-stone-600 mt-2 line-clamp-2">${escapeHtml(s.description || '')}</p>`;
            card.onclick = () => showDetail(s.id);
            list.appendChild(card);
        });
    } catch (err) {
        if (err.message.includes('令牌') || err.message.includes('鉴权')) {
            logout();
        } else {
            toast(err.message);
        }
    }
}

// ---------- 新建体系 ----------
function initGenForm() {
    const form = document.getElementById('genForm');
    form.onsubmit = async (e) => {
        e.preventDefault();
        const msg = document.getElementById('genMsg');
        msg.textContent = '';
        const fd = new FormData(form);
        const locked = fd.getAll('locked');
        try {
            const data = await request('/systems/generate', {
                method: 'POST',
                body: JSON.stringify({
                    name: fd.get('name') || '',
                    civilization: fd.get('civilization'),
                    radix: parseInt(fd.get('radix'), 10),
                    currency_count: parseInt(fd.get('currency_count'), 10),
                    locked_fields: locked
                })
            });
            toast('体系已生成');
            showDetail(data.id);
        } catch (err) {
            msg.textContent = err.message;
        }
    };
    document.getElementById('cancelGenBtn').onclick = () => {
        showView('listView');
    };
}

// ---------- 体系详情 ----------
let currentSystem = null;

async function showDetail(id) {
    try {
        const s = await request('/systems/' + id);
        currentSystem = s;
        renderDetail(s);
        showView('detailView');
    } catch (err) {
        toast(err.message);
        showView('listView');
    }
}

function renderDetail(s) {
    document.getElementById('detailName').textContent = s.name;
    document.getElementById('detailMeta').textContent =
        `${civLabel(s.civilization)} · 基础单位 ${s.base_unit} · ${s.radix}进制 · 创建于 ${s.created_at?.slice(0, 10) || '-'}`;

    const body = document.getElementById('detailBody');
    body.innerHTML = '';
    body.appendChild(descBlock(s.description));
    body.appendChild(currencyTable(s));
    body.appendChild(rateTable(s));
    body.appendChild(productSection(s));
    body.appendChild(serviceSection(s));
    body.appendChild(wageTable(s));
    body.appendChild(estateTable(s));
    body.appendChild(eventList(s));
    body.appendChild(blackMarketTable(s));
    initRegenPanel(s);
}

function descBlock(desc) {
    const wrap = document.createElement('div');
    wrap.className = 'bg-amber-50 border-l-4 border-amber-500 p-3 rounded text-sm';
    wrap.textContent = desc || '（暂无描述）';
    return wrap;
}

function section(title, contentNode) {
    const wrap = document.createElement('div');
    wrap.className = 'bg-white rounded-lg shadow p-4';
    const h = document.createElement('h3');
    h.className = 'font-medium mb-3 text-stone-700';
    h.textContent = title;
    wrap.appendChild(h);
    wrap.appendChild(contentNode);
    return wrap;
}

function currencyTable(s) {
    const tbl = document.createElement('table');
    tbl.className = 'w-full text-sm';
    tbl.innerHTML = `<thead><tr class="bg-stone-100">
        <th class="border px-2 py-1 text-left">名称</th>
        <th class="border px-2 py-1 text-left">符号</th>
        <th class="border px-2 py-1 text-left">材质</th>
        <th class="border px-2 py-1 text-right">面值</th>
        <th class="border px-2 py-1 text-left">直径</th>
        <th class="border px-2 py-1 text-left">正面</th>
        <th class="border px-2 py-1 text-left">背面</th>
        <th class="border px-2 py-1 text-left">流通地</th>
    </tr></thead>`;
    const tbody = document.createElement('tbody');
    (s.currencies || []).forEach(c => {
        const tr = document.createElement('tr');
        tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(c.name)}</td>
            <td class="border px-2 py-1">${escapeHtml(c.symbol)}</td>
            <td class="border px-2 py-1">${escapeHtml(c.material)}</td>
            <td class="border px-2 py-1 text-right">${c.face_value}</td>
            <td class="border px-2 py-1">${escapeHtml(c.diameter)}</td>
            <td class="border px-2 py-1">${escapeHtml(c.obverse)}</td>
            <td class="border px-2 py-1">${escapeHtml(c.reverse)}</td>
            <td class="border px-2 py-1">${escapeHtml(c.accepted_in)}</td>`;
        tbody.appendChild(tr);
    });
    tbl.appendChild(tbody);
    return section('货币单位（1 ' + (s.currencies?.[0]?.name || '') + ' = ' + s.radix + ' 倍进位）', tbl);
}

function rateTable(s) {
    const tbl = document.createElement('table');
    tbl.className = 'w-full text-sm';
    tbl.innerHTML = `<thead><tr class="bg-stone-100">
        <th class="border px-2 py-1 text-left">来源</th>
        <th class="border px-2 py-1 text-left">目标</th>
        <th class="border px-2 py-1 text-left">比例</th>
        <th class="border px-2 py-1 text-left">说明</th>
    </tr></thead>`;
    const tbody = document.createElement('tbody');
    (s.exchange_rates || []).forEach(r => {
        const tr = document.createElement('tr');
        tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(r.from_unit)}</td>
            <td class="border px-2 py-1">${escapeHtml(r.to_unit)}</td>
            <td class="border px-2 py-1">${escapeHtml(r.rate)}</td>
            <td class="border px-2 py-1">${escapeHtml(r.note)}</td>`;
        tbody.appendChild(tr);
    });
    tbl.appendChild(tbody);
    return section('兑换关系', tbl);
}

function productSection(s) {
    const wrap = document.createElement('div');
    wrap.className = 'space-y-3 text-sm';
    const cats = groupBy(s.products || [], 'category');
    Object.keys(cats).forEach(cat => {
        const sub = document.createElement('div');
        sub.innerHTML = `<h4 class="font-medium text-stone-600 mb-1">${cat}</h4>`;
        const tbl = document.createElement('table');
        tbl.className = 'w-full';
        tbl.innerHTML = `<thead><tr class="bg-stone-100">
            <th class="border px-2 py-1 text-left">商品</th>
            <th class="border px-2 py-1 text-right">价格</th>
            <th class="border px-2 py-1 text-left">单位</th>
            <th class="border px-2 py-1 text-left">地区</th>
            <th class="border px-2 py-1 text-left">品质</th>
        </tr></thead>`;
        const tbody = document.createElement('tbody');
        cats[cat].forEach(p => {
            const tr = document.createElement('tr');
            tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(p.name)}</td>
                <td class="border px-2 py-1 text-right">${p.price}</td>
                <td class="border px-2 py-1">${escapeHtml(p.unit)}</td>
                <td class="border px-2 py-1">${escapeHtml(p.region)}</td>
                <td class="border px-2 py-1">${escapeHtml(p.quality)}</td>`;
            tbody.appendChild(tr);
        });
        tbl.appendChild(tbody);
        sub.appendChild(tbl);
        wrap.appendChild(sub);
    });
    return section('商品价格（单位：' + s.base_unit + '）', wrap);
}

function serviceSection(s) {
    const wrap = document.createElement('div');
    wrap.className = 'space-y-3 text-sm';
    const cats = groupBy(s.services || [], 'category');
    Object.keys(cats).forEach(cat => {
        const sub = document.createElement('div');
        sub.innerHTML = `<h4 class="font-medium text-stone-600 mb-1">${cat}</h4>`;
        const tbl = document.createElement('table');
        tbl.className = 'w-full';
        tbl.innerHTML = `<thead><tr class="bg-stone-100">
            <th class="border px-2 py-1 text-left">服务</th>
            <th class="border px-2 py-1 text-right">价格</th>
            <th class="border px-2 py-1 text-left">单位</th>
            <th class="border px-2 py-1 text-left">地区</th>
        </tr></thead>`;
        const tbody = document.createElement('tbody');
        cats[cat].forEach(sv => {
            const tr = document.createElement('tr');
            tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(sv.name)}</td>
                <td class="border px-2 py-1 text-right">${sv.price}</td>
                <td class="border px-2 py-1">${escapeHtml(sv.unit)}</td>
                <td class="border px-2 py-1">${escapeHtml(sv.region)}</td>`;
            tbody.appendChild(tr);
        });
        tbl.appendChild(tbody);
        sub.appendChild(tbl);
        wrap.appendChild(sub);
    });
    return section('服务价格（单位：' + s.base_unit + '）', wrap);
}

function wageTable(s) {
    const tbl = document.createElement('table');
    tbl.className = 'w-full text-sm';
    tbl.innerHTML = `<thead><tr class="bg-stone-100">
        <th class="border px-2 py-1 text-left">职业</th>
        <th class="border px-2 py-1 text-right">月薪</th>
        <th class="border px-2 py-1 text-left">包含</th>
    </tr></thead>`;
    const tbody = document.createElement('tbody');
    (s.wages || []).forEach(w => {
        const tr = document.createElement('tr');
        tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(w.occupation)}</td>
            <td class="border px-2 py-1 text-right">${w.monthly}</td>
            <td class="border px-2 py-1">${escapeHtml(w.includes)}</td>`;
        tbody.appendChild(tr);
    });
    tbl.appendChild(tbody);
    return section('工资水平（单位：' + s.base_unit + '/月）', tbl);
}

function estateTable(s) {
    const tbl = document.createElement('table');
    tbl.className = 'w-full text-sm';
    tbl.innerHTML = `<thead><tr class="bg-stone-100">
        <th class="border px-2 py-1 text-left">类型</th>
        <th class="border px-2 py-1 text-left">位置</th>
        <th class="border px-2 py-1 text-left">面积</th>
        <th class="border px-2 py-1 text-right">价格</th>
    </tr></thead>`;
    const tbody = document.createElement('tbody');
    (s.real_estate || []).forEach(r => {
        const tr = document.createElement('tr');
        tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(r.type)}</td>
            <td class="border px-2 py-1">${escapeHtml(r.location)}</td>
            <td class="border px-2 py-1">${escapeHtml(r.area)}</td>
            <td class="border px-2 py-1 text-right">${r.price}</td>`;
        tbody.appendChild(tr);
    });
    tbl.appendChild(tbody);
    return section('土地房产（单位：' + s.base_unit + '）', tbl);
}

function eventList(s) {
    const ul = document.createElement('ul');
    ul.className = 'space-y-2 text-sm';
    (s.economic_events || []).forEach(e => {
        const li = document.createElement('li');
        li.className = 'border-l-4 border-rose-400 pl-3';
        li.innerHTML = `<div class="font-medium">${escapeHtml(e.name)} <span class="text-xs text-stone-400">[${escapeHtml(e.type)} · ${escapeHtml(e.magnitude)} · ${escapeHtml(e.duration)}]</span></div>
            <div class="text-stone-600">${escapeHtml(e.cause)}</div>
            <div class="text-stone-600">影响：${escapeHtml(e.impact)}</div>`;
        ul.appendChild(li);
    });
    return section('经济情景', ul);
}

function blackMarketTable(s) {
    const tbl = document.createElement('table');
    tbl.className = 'w-full text-sm';
    tbl.innerHTML = `<thead><tr class="bg-stone-100">
        <th class="border px-2 py-1 text-left">类别</th>
        <th class="border px-2 py-1 text-left">名称</th>
        <th class="border px-2 py-1 text-left">风险</th>
        <th class="border px-2 py-1 text-right">价格</th>
    </tr></thead>`;
    const tbody = document.createElement('tbody');
    (s.black_market || []).forEach(b => {
        const tr = document.createElement('tr');
        tr.innerHTML = `<td class="border px-2 py-1">${escapeHtml(b.category)}</td>
            <td class="border px-2 py-1">${escapeHtml(b.name)}</td>
            <td class="border px-2 py-1 text-rose-600">${escapeHtml(b.risk_level)}</td>
            <td class="border px-2 py-1 text-right">${b.price}</td>`;
        tbody.appendChild(tr);
    });
    tbl.appendChild(tbody);
    return section('黑市价格（单位：' + s.base_unit + '）', tbl);
}

function groupBy(arr, key) {
    return arr.reduce((acc, item) => {
        const k = item[key];
        (acc[k] = acc[k] || []).push(item);
        return acc;
    }, {});
}

// ---------- 局部重生成 ----------
function initRegenPanel(s) {
    const box = document.getElementById('regenChecks');
    box.innerHTML = '';
    const sections = ['currencies', 'products', 'services', 'wages', 'real_estate', 'economic_events', 'black_market'];
    const labels = {
        currencies: '货币单位', products: '商品价格', services: '服务价格', wages: '工资水平',
        real_estate: '土地房产', economic_events: '经济情景', black_market: '黑市价格'
    };
    const locked = s.locked_fields || [];
    sections.forEach(sec => {
        const label = document.createElement('label');
        label.className = 'flex items-center gap-2';
        const isLocked = locked.includes(sec);
        label.innerHTML = `<input type="checkbox" value="${sec}" ${isLocked ? 'disabled' : ''}> ${labels[sec]}${isLocked ? ' 🔒' : ''}`;
        box.appendChild(label);
    });
    const btn = document.getElementById('regenBtn');
    btn.onclick = async () => {
        const msg = document.getElementById('regenMsg');
        msg.textContent = '';
        const checked = Array.from(box.querySelectorAll('input[type=checkbox]:checked')).map(i => i.value);
        if (checked.length === 0) { msg.textContent = '请至少选择一个章节'; return; }
        try {
            const data = await request('/systems/' + s.id + '/regenerate', {
                method: 'POST',
                body: JSON.stringify({ sections: checked })
            });
            currentSystem = data;
            renderDetail(data);
            toast('已重新生成');
        } catch (err) {
            msg.textContent = err.message;
        }
    };
}

// ---------- 导出与删除 ----------
function initDetailActions() {
    document.querySelectorAll('.exportBtn').forEach(btn => {
        btn.onclick = () => {
            if (!currentSystem) return;
            const fmt = btn.dataset.fmt;
            const url = `${API}/systems/${currentSystem.id}/export?format=${fmt}`;
            const token = getToken();
            if (fmt === 'pdf') {
                window.open(url + '&t=' + encodeURIComponent(token), '_blank');
                return;
            }
            fetch(url, { headers: { 'Authorization': 'Bearer ' + token } })
                .then(r => r.blob())
                .then(blob => {
                    const a = document.createElement('a');
                    a.href = URL.createObjectURL(blob);
                    a.download = currentSystem.name + (fmt === 'json' ? '.json' : '.txt');
                    a.click();
                    URL.revokeObjectURL(a.href);
                })
                .catch(err => toast(err.message));
        };
    });
    document.getElementById('deleteBtn').onclick = async () => {
        if (!currentSystem) return;
        if (!confirm('确定删除该体系？此操作不可撤销。')) return;
        try {
            await request('/systems/' + currentSystem.id, { method: 'DELETE' });
            toast('已删除');
            showView('listView');
            loadSystems();
        } catch (err) {
            toast(err.message);
        }
    };
}

// ---------- 退出 ----------
function logout() {
    clearToken();
    updateNav();
    showView('authView');
}

// ---------- 初始化 ----------
function init() {
    initAuthTabs();
    initGenForm();
    initDetailActions();

    document.getElementById('navLogoutBtn').onclick = logout;
    document.getElementById('navListBtn').onclick = () => { showView('listView'); loadSystems(); };
    document.getElementById('navNewBtn').onclick = () => showView('newView');
    document.getElementById('goNewBtn').onclick = () => showView('newView');

    if (getToken()) {
        updateNav();
        showView('listView');
        loadSystems();
    } else {
        showView('authView');
    }
}

document.addEventListener('DOMContentLoaded', init);
