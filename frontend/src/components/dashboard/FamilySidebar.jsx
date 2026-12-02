import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useLayoutEffect, useRef, useState } from "react";
import { formatAge, formatDate, todayIn } from "../../utils/dates";
import { characterFor } from "../../utils/characters";
import { navigationItems } from "../../utils/navigation";
import AnimalFace from "../common/AnimalFace";
import Brand from "../common/Brand";
import NavigationIcon from "./NavigationIcon";

export default function FamilySidebar({ families, family, children, child, timezone, onSelectFamily, onSelectChild,
  collapsed, toggleSidebar, openAddChild, signOut, loggingOut, addChildButton }) {
  const pathname = usePathname();
  const router = useRouter();
  const isChildPage = pathname === "/" || pathname === "/imunisasi";
  const today = timezone && todayIn(timezone);
  const toggleLabel = collapsed ? "Perluas bilah samping" : "Ciutkan bilah samping";
  const logoutLabel = loggingOut ? "Sedang keluar…" : "Keluar";
  const sidebar = useRef(null);
  const tooltip = useRef(null);
  const [hovered, setHovered] = useState(null);
  const [focused, setFocused] = useState(null);
  const anchor = hovered || focused;

  useLayoutEffect(() => {
    if (!collapsed || !anchor) return;
    if (!anchor.isConnected) {
      setHovered(null);
      setFocused(null);
      return;
    }
    const rail = sidebar.current;
    const tip = tooltip.current;
    function placeTooltip() {
      const railBox = rail.getBoundingClientRect();
      const box = anchor.getBoundingClientRect();
      const center = box.top + box.height / 2;
      tip.style.top = center + "px";
      tip.style.left = railBox.right + "px";
      tip.style.setProperty("--tooltip-bridge", Math.max(0, railBox.right - box.right) + 1 + "px");
      tip.style.visibility = center >= railBox.top && center <= railBox.bottom ? "" : "hidden";
    }
    function dismiss(event) {
      if (event.key !== "Escape") return;
      setHovered(null);
      setFocused(null);
    }
    placeTooltip();
    const observer = new ResizeObserver(placeTooltip);
    observer.observe(rail);
    rail.addEventListener("scroll", placeTooltip);
    window.addEventListener("resize", placeTooltip);
    window.addEventListener("keydown", dismiss);
    return () => {
      observer.disconnect();
      rail.removeEventListener("scroll", placeTooltip);
      window.removeEventListener("resize", placeTooltip);
      window.removeEventListener("keydown", dismiss);
    };
  }, [collapsed, anchor, children, pathname, logoutLabel]);

  return (
    <aside ref={sidebar} className="sidebar" aria-label="Ruang keluarga" data-compact={!isChildPage}
      onPointerOver={(event) => {
        if (event.pointerType === "touch" || event.target.closest(".rail-tooltip")) return;
        setHovered(event.target.closest("a[aria-label], button[aria-label]"));
      }} onPointerLeave={() => setHovered(null)}
      onFocus={(event) => {
        const control = event.target.closest("a:focus-visible[aria-label], button:focus-visible[aria-label]");
        if (control) setHovered(null);
        setFocused(control);
      }}
      onBlur={() => setFocused(null)}>
      <div className="sidebar-heading">
        <Brand workspace />
        <button type="button" className="sidebar-control sidebar-toggle" aria-label={toggleLabel}
          aria-expanded={!collapsed} aria-controls="sidebar-navigation" onClick={() => {
            setHovered(null);
            setFocused(null);
            toggleSidebar();
          }}>
          <NavigationIcon icon={collapsed ? "expand" : "collapse"} />
        </button>
      </div>
      <div className="sidebar-navigation" id="sidebar-navigation">
        {family && <label className="family-choice">
          <span>Ruang keluarga</span>
          <select value={family.id} onChange={(event) => onSelectFamily(event.target.value)}>
            {families.map((entry) => <option key={entry.id} value={entry.id}>{entry.name}</option>)}
          </select>
        </label>}
        {family && children && <section className="children-panel" aria-label="Profil anak">
          {children.length > 0 && <h2>Profil anak</h2>}
          {children.length > 0 && <ul className="character-strip">
            {children.map((entry) => {
              const character = characterFor(entry.id);
              const age = formatAge(entry.birth_date, today, { short: true });
              return (
                <li key={entry.id}>
                  <button className={`character-card ribbon-${character.ribbon}`} type="button"
                    aria-label={entry.name} aria-pressed={entry.id === child?.id} onClick={() => {
                      onSelectChild(entry.id);
                      if (!isChildPage) router.push("/");
                    }}>
                    <span className="character-portrait"><AnimalFace animal={character.animal} /></span>
                    <span className="character-details">
                      <strong className="name-plate">{entry.name}</strong>
                      <span className="chip">{age}</span>
                      <span className="character-birthday">{formatDate.format(new Date(entry.birth_date))}</span>
                    </span>
                  </button>
                </li>
              );
            })}
          </ul>}
          <button ref={addChildButton} type="button" className="sidebar-control add-child"
            aria-label="Tambah anak" aria-haspopup="dialog" onClick={openAddChild}>
            <NavigationIcon icon="plus" />
            <span className="sidebar-label">Tambah anak</span>
          </button>
        </section>}
        <nav className="workspace-nav" aria-label="Navigasi utama">
          {navigationItems.map(({ href, label, icon }) => (
            <Link key={href} href={href} className="sidebar-control" aria-label={label}
              aria-current={pathname === href ? "page" : undefined}>
              <NavigationIcon icon={icon} />
              <span className="sidebar-label">{label}</span>
            </Link>
          ))}
        </nav>
      </div>
      <button type="button" className="sidebar-control sidebar-logout" aria-label={logoutLabel}
        disabled={loggingOut} onClick={signOut}>
        <NavigationIcon icon="logout" />
        <span className="sidebar-label">{logoutLabel}</span>
      </button>
      {collapsed && anchor?.isConnected && <span ref={tooltip} className="rail-tooltip" role="tooltip">
        {anchor.matches(".sidebar-logout") ? logoutLabel : anchor.getAttribute("aria-label")}
      </span>}
    </aside>
  );
}
