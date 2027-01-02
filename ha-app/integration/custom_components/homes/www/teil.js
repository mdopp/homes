// One entry of Home Assistant's menu: Homes' page for it, as the person signed in.
class HomesTeil extends HTMLElement {
  set hass(h) { this._h = h; this._farbe(); this._los(); }
  set narrow(n) { this._n = n; if (this._m) this._m.hidden = !n; }
  set panel(p) { this._p = p; this._los(); }
  _dunkel() { return this._h?.themes?.darkMode ? 'dark' : 'light'; }
  _farbe() { const d = this._f?.contentDocument?.documentElement; if (d && d.dataset.theme !== this._dunkel()) d.dataset.theme = this._dunkel(); }
  async _los() {
    if (this._da || !this._h || !this._p) return;
    this._da = true;
    this.style.cssText = 'display:flex;flex-direction:column;height:100%;background:var(--primary-background-color)';
    const m = this._m = document.createElement('button');
    m.type = 'button'; m.hidden = !this._n; m.setAttribute('aria-label', 'Menü');
    m.style.cssText = 'align-self:flex-start;width:48px;height:48px;margin:4px 0 0 8px;border:0;background:none;color:var(--primary-text-color);font-size:24px';
    m.textContent = '☰';
    m.addEventListener('click', () => this.dispatchEvent(new Event('hass-toggle-menu', { bubbles: true, composed: true })));
    const f = this._f = document.createElement('iframe');
    f.title = this._p.config.name; f.style.cssText = 'flex:1;border:0;width:100%'; f.allow = 'autoplay; fullscreen';
    this.replaceChildren(m, f);
    await this._rein();
  }
  async _rein() {
    try {
      const a = await this._h.fetchWithAuth('/api/homes/sitzung', { method: 'POST' });
      if (!a.ok) throw new Error(a.status);
      const q = new URLSearchParams({ teile: this._p.config.teile, name: this._p.config.name, aussehen: this._dunkel() });
      this._f.src = '/api/homes/p/?' + q + '#' + this._p.config.teile.split(',')[0];
    } catch (e) {
      const t = document.createElement('p');
      t.style.cssText = 'padding:24px;color:var(--primary-text-color)';
      t.textContent = 'Homes antwortet gerade nicht. ';
      const b = document.createElement('button'); b.textContent = 'Noch einmal';
      b.addEventListener('click', () => { this._da = false; this._los(); });
      t.append(b); this.replaceChildren(t);
    }
  }
}
customElements.define('homes-teil', HomesTeil);
