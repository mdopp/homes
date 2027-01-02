// One entry of Home Assistant's menu: Homes' page for it, as the person signed in.
const STIL = `homes-teil iframe{display:block;border:0;width:100%;height:100%}
homes-teil>button{display:none;position:absolute;left:8px;top:4px;z-index:1;width:48px;height:48px;border:0;background:none;color:var(--primary-text-color);font-size:22px}
homes-teil[schmal]>button{display:block}
homes-teil>div{max-width:640px;box-sizing:border-box;margin:0 auto;padding:12px 24px;color:var(--primary-text-color)}
homes-teil h1{font-size:22px;font-weight:400;line-height:32px;margin:0 0 16px}homes-teil[schmal] h1{padding-left:48px}
homes-teil div>p{font-size:17px;line-height:1.5;margin:0 0 24px;color:var(--secondary-text-color)}
homes-teil a{display:inline-block;padding:14px 22px;border-radius:12px;background:var(--primary-color);color:var(--text-primary-color);text-decoration:none;font-weight:600}`;

class HomesTeil extends HTMLElement {
  set hass(h) { this._h = h; this._farbe(); this._los(); }
  set narrow(n) { this._n = n; this.toggleAttribute('schmal', !!n); this._farbe(); }
  set panel(p) { this._p = p; this._los(); }
  _dunkel() { return this._h?.themes?.darkMode ? 'dark' : 'light'; }
  _farbe() { const d = this._f?.contentDocument?.documentElement; if (!d) return; if (d.dataset.theme !== this._dunkel()) d.dataset.theme = this._dunkel(); d.toggleAttribute('data-schmal', !!this._n); }
  async _los() {
    if (this._da || !this._h || !this._p) return;
    this._da = true;
    this.style.cssText = 'position:relative;display:block;height:100dvh;overflow:auto;background:var(--primary-background-color)';
    const m = this._m = document.createElement('button');
    m.type = 'button'; m.setAttribute('aria-label', 'Menü');
    m.textContent = '☰';
    m.addEventListener('click', () => this.dispatchEvent(new Event('hass-toggle-menu', { bubbles: true, composed: true })));
    const f = this._f = document.createElement('iframe');
    f.title = this._p.config.name; f.allow = 'autoplay; fullscreen';
    f.addEventListener('load', () => this._farbe());
    const s = document.createElement('style'); s.textContent = STIL;
    this.replaceChildren(s, m, f);
    if (this._p.config.link) this._link(); else await this._rein();
  }
  // A program beside Homes keeps its own door and its second factor.
  _link() {
    const c = this._p.config, d = document.createElement('div'), h = document.createElement('h1'), t = document.createElement('p'), a = document.createElement('a');
    h.textContent = c.name;
    t.textContent = c.text;
    a.href = c.link; a.target = '_blank'; a.rel = 'noopener noreferrer'; a.textContent = c.name + ' öffnen';
    d.append(h, t, a); this._f.replaceWith(d); this._f = null;
    if (c.direkt) location.replace(c.link); // in this entry's place, so that „back“ leads to where somebody came from
  }
  async _rein() {
    try {
      const a = await this._h.fetchWithAuth('/api/homes/sitzung', { method: 'POST' });
      if (!a.ok) throw new Error(a.status);
      const q = new URLSearchParams({ teile: this._p.config.teile.join(','), name: this._p.config.name, aussehen: this._dunkel() });
      this._f.src = '/api/homes/p/?' + q + '#' + this._p.config.teile[0];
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
