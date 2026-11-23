(() => {
  const keSen = (teks) => {
    const n = parseFloat(String(teks || "").trim().replace(",", "."));
    return Number.isFinite(n) ? Math.round(n * 100) : 0;
  };

  const tampilRupiahBulat = (nilaiRupiah) => {
    const neg = nilaiRupiah < 0;
    const bulat = Math.round(Math.abs(nilaiRupiah)).toString();
    const grup = bulat.replace(/\B(?=(\d{3})+(?!\d))/g, ".");
    return (neg ? "−" : "") + "Rp " + grup;
  };

  // Toggle sembunyikan/tampilkan saldo di beranda nasabah.
  document.querySelectorAll("[data-saldo-toggle]").forEach((btn) => {
    const target = document.querySelector("[data-saldo-value]");
    if (!target) return;
    const asli = target.dataset.saldoOriginal || target.textContent;
    target.dataset.saldoOriginal = asli;

    btn.addEventListener("click", () => {
      const sembunyi = target.dataset.hidden === "true";
      if (sembunyi) {
        target.textContent = asli;
        target.dataset.hidden = "false";
        btn.textContent = "Sembunyikan";
        btn.setAttribute("aria-pressed", "false");
      } else {
        target.textContent = "Rp ••••••";
        target.dataset.hidden = "true";
        btn.textContent = "Tampilkan";
        btn.setAttribute("aria-pressed", "true");
      }
    });
  });

  // Tambah / hapus baris dinamis pada form setoran.
  document.querySelectorAll("[data-setoran-rows]").forEach((box) => {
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

  // Hitung ringkasan setoran secara live (server tetap menghitung ulang saat POST).
  const formSetoran = document.querySelector("[data-setoran]");
  if (!formSetoran) return;

  const selectNasabah = formSetoran.querySelector('[name="nasabah_id"]');
  const infoSaldo = formSetoran.querySelector("[data-nasabah-saldo]");
  const infoTunggakan = formSetoran.querySelector("[data-nasabah-tunggakan]");

  const sumTotal = formSetoran.querySelector("[data-sum-total]");
  const sumPotongan = formSetoran.querySelector("[data-sum-potongan]");
  const sumMasuk = formSetoran.querySelector("[data-sum-masuk]");
  const sumSaldoSebelum = formSetoran.querySelector("[data-sum-saldo-sebelum]");
  const sumSaldoSesudah = formSetoran.querySelector("[data-sum-saldo-sesudah]");
  const sumSisaTunggakan = formSetoran.querySelector("[data-sum-sisa-tunggakan]");

  const hitungSetoran = () => {
    const opsiNasabah = selectNasabah && selectNasabah.options[selectNasabah.selectedIndex];
    const saldoSebelum = opsiNasabah && opsiNasabah.value ? parseFloat(opsiNasabah.dataset.saldo || "0") || 0 : 0;
    const tunggakanSebelum = opsiNasabah && opsiNasabah.value ? parseFloat(opsiNasabah.dataset.tunggakan || "0") || 0 : 0;

    if (infoSaldo) {
      infoSaldo.textContent = opsiNasabah && opsiNasabah.value ? "Saldo: " + tampilRupiahBulat(saldoSebelum) : "Saldo: —";
    }
    if (infoTunggakan) {
      infoTunggakan.textContent = opsiNasabah && opsiNasabah.value ? "Tunggakan: " + tampilRupiahBulat(tunggakanSebelum) : "Tunggakan: —";
    }

    let total = 0;
    formSetoran.querySelectorAll("[data-row]").forEach((row) => {
      const sel = row.querySelector("select");
      const opsi = sel && sel.options[sel.selectedIndex];
      const hargaEl = row.querySelector("[data-row-harga]");
      const subEl = row.querySelector("[data-row-subtotal]");
      const beratInput = row.querySelector('[name="berat_kg"]');

      const harga = opsi && opsi.value ? parseFloat(opsi.dataset.harga || "0") || 0 : 0;
      const beratSen = keSen(beratInput && beratInput.value);
      const sub = beratSen > 0 && opsi && opsi.value ? Math.round((beratSen * harga)) / 100 : 0;

      if (hargaEl) hargaEl.textContent = opsi && opsi.value ? tampilRupiahBulat(harga) : "—";
      if (subEl) subEl.textContent = sub > 0 ? tampilRupiahBulat(sub) : "Rp 0";
      total += sub;
    });

    const potongan = Math.min(total, tunggakanSebelum);
    const masuk = total - potongan;
    const saldoSesudah = saldoSebelum + masuk;
    const sisaTunggakan = tunggakanSebelum - potongan;

    if (sumTotal) sumTotal.textContent = tampilRupiahBulat(total);
    if (sumPotongan) sumPotongan.textContent = potongan > 0 ? "−" + tampilRupiahBulat(potongan) : "Rp 0";
    if (sumMasuk) sumMasuk.textContent = tampilRupiahBulat(masuk);
    if (sumSaldoSebelum) sumSaldoSebelum.textContent = tampilRupiahBulat(saldoSebelum);
    if (sumSaldoSesudah) sumSaldoSesudah.textContent = tampilRupiahBulat(saldoSesudah);
    if (sumSisaTunggakan) sumSisaTunggakan.textContent = tampilRupiahBulat(sisaTunggakan);
  };

  formSetoran.addEventListener("input", hitungSetoran);
  formSetoran.addEventListener("change", hitungSetoran);
  formSetoran.addEventListener("rows:changed", hitungSetoran);
  hitungSetoran();
})();
