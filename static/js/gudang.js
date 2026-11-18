(() => {
  const keSeperseratus = (teks) => {
    const n = parseFloat(String(teks || "").trim().replace(",", "."));
    return Number.isFinite(n) ? Math.round(n * 100) : 0;
  };
  const tampilKg = (h) => {
    const s = (Math.abs(h) / 100).toFixed(2).replace(".", ",").replace(/,?0+$/, "");
    return (h < 0 ? "−" : "") + s + " kg";
  };
  const tampilRupiah = (h) => {
    const bulat = Math.round(Math.abs(h) / 100).toString();
    const grup = bulat.replace(/\B(?=(\d{3})+(?!\d))/g, ".");
    return (h < 0 ? "−" : "") + "Rp " + grup;
  };

  // ---- tambah / hapus baris ----
  document.querySelectorAll("[data-rows]").forEach((box) => {
    const templ = box.querySelector("template[data-row-template]");
    const daftar = box.querySelector("[data-row-list]");
    const tambah = box.querySelector("[data-add-row]");
    const maks = Number(box.dataset.max || 50);
    if (!templ || !daftar) return;

    const baris = () => daftar.querySelectorAll("[data-row]");

    if (tambah) {
      tambah.addEventListener("click", () => {
        if (baris().length >= maks) return;
        daftar.appendChild(templ.content.cloneNode(true));
        box.dispatchEvent(new CustomEvent("rows:changed", { bubbles: true }));
      });
    }

    daftar.addEventListener("click", (e) => {
      const tombol = e.target.closest("[data-remove-row]");
      if (!tombol) return;
      const row = tombol.closest("[data-row]");
      if (baris().length > 1) {
        row.remove();
      } else {
        row.querySelectorAll("input").forEach((i) => (i.value = ""));
        row.querySelectorAll("select").forEach((s) => (s.selectedIndex = 0));
      }
      box.dispatchEvent(new CustomEvent("rows:changed", { bubbles: true }));
    });
  });

  const formPemilahan = document.querySelector("[data-pemilahan]");
  if (formPemilahan) {
    const campur = formPemilahan.querySelector('[name="berat_campur_kg"]');
    const residu = formPemilahan.querySelector('[name="berat_residu_kg"]');
    const lencana = formPemilahan.querySelector("[data-balance]");
    const totalEl = formPemilahan.querySelector("[data-total-hasil]");
    const kirim = formPemilahan.querySelector("[data-submit]");

    const hitung = () => {
      let hasil = 0;
      formPemilahan.querySelectorAll('[name="berat_hasil_kg"]').forEach((i) => {
        hasil += keSeperseratus(i.value);
      });
      const total = hasil + keSeperseratus(residu && residu.value);
      const awal = keSeperseratus(campur && campur.value);
      if (totalEl) totalEl.textContent = tampilKg(total);
      if (!lencana) return;

      lencana.className = "badge";
      if (awal <= 0 && total <= 0) {
        lencana.textContent = "Belum diisi";
        lencana.classList.add("badge-neutral");
      } else if (total > awal) {
        lencana.textContent = "Lebih " + tampilKg(total - awal);
        lencana.classList.add("badge-danger");
      } else if (total === awal) {
        lencana.textContent = "Sesuai";
        lencana.classList.add("badge-success");
      } else {
        lencana.textContent = "Kurang " + tampilKg(awal - total) + " (dianggap susut)";
        lencana.classList.add("badge-warning");
      }
      if (kirim) kirim.disabled = total > awal;
    };
    formPemilahan.addEventListener("input", hitung);
    formPemilahan.addEventListener("rows:changed", hitung);
    hitung();
  }

  const formPenjualan = document.querySelector("[data-penjualan]");
  if (formPenjualan) {
    const jenisEl = formPenjualan.querySelector("[data-sum-jenis]");
    const beratEl = formPenjualan.querySelector("[data-sum-berat]");
    const nilaiEl = formPenjualan.querySelector("[data-sum-nilai]");

    const hitung = () => {
      let jenis = 0;
      let berat = 0;
      let nilai = 0;
      formPenjualan.querySelectorAll("[data-row]").forEach((row) => {
        const pilih = row.querySelector("select");
        const opsi = pilih && pilih.options[pilih.selectedIndex];
        const info = row.querySelector("[data-stok-info]");
        if (info) {
          info.textContent = opsi && opsi.value ? "Stok " + tampilKg(keSeperseratus(opsi.dataset.stok)) : "";
        }
        const b = keSeperseratus(row.querySelector('[name="berat_kg"]').value);
        if (!opsi || !opsi.value || b <= 0) return;
        const isian = row.querySelector('[name="harga_jual_kg"]').value;
        const harga = isian.trim() !== "" ? keSeperseratus(isian) : keSeperseratus(opsi.dataset.harga);
        jenis += 1;
        berat += b;
        nilai += Math.round((b * harga) / 100);
      });
      if (jenisEl) jenisEl.textContent = String(jenis);
      if (beratEl) beratEl.textContent = tampilKg(berat);
      if (nilaiEl) nilaiEl.textContent = tampilRupiah(nilai);
    };
    formPenjualan.addEventListener("input", hitung);
    formPenjualan.addEventListener("change", hitung);
    formPenjualan.addEventListener("rows:changed", hitung);
    hitung();
  }

  document.querySelectorAll("[data-print]").forEach((tombol) => {
    tombol.addEventListener("click", () => window.print());
  });
})();
