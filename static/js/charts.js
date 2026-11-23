(function () {
  "use strict";

  var KONFIGURASI = {
    "chart-setoran": { label: "Setoran (kg)", satuan: "kg", horizontal: false, type: "bar" },
    "chart-stok": { label: "Stok per jenis (kg)", satuan: "kg", horizontal: true, type: "bar" },
    "chart-laba": { label: "Keuntungan per jenis", satuan: "Rp", horizontal: false, type: "bar" },
    "chart-kontribusi": { label: "Kontribusi sampah (kg)", satuan: "kg", horizontal: false, type: "line" }
  };

  var HIJAU = "#0b6b3a";
  var KUNING = "#f2b705";
  var GARIS = "#e5e7eb";
  var TEKS = "#374151";
  var nf = new Intl.NumberFormat("id-ID", { maximumFractionDigits: 2 });

  function formatNilai(nilai, satuan) {
    if (typeof nilai !== "number" || !isFinite(nilai)) {
      return "-";
    }
    if (satuan === "Rp") {
      return "Rp " + nf.format(nilai);
    }
    return nf.format(nilai) + " " + satuan;
  }

  function bacaData(id) {
    var el = document.getElementById(id);
    if (!el) {
      return null;
    }
    try {
      var data = JSON.parse(el.textContent);
      if (!data || !Array.isArray(data.labels) || !Array.isArray(data.values)) {
        return null;
      }
      if (data.labels.length !== data.values.length || data.labels.length === 0) {
        return null;
      }
      var nilai = data.values.map(function (v) { return typeof v === "number" ? v : Number(v); });
      if (nilai.some(function (v) { return !isFinite(v); })) {
        return null;
      }
      data.values = nilai;
      return data;
    } catch (err) {
      return null;
    }
  }

  function warnaBar(jumlah, sorot) {
    var hasil = [];
    for (var i = 0; i < jumlah; i += 1) {
      hasil.push(i === sorot ? KUNING : HIJAU);
    }
    return hasil;
  }

  function sumbuNilai(cfg) {
    if (cfg.horizontal) {
      return {
        x: {
          beginAtZero: true,
          grid: { color: GARIS },
          ticks: { color: TEKS, callback: function (v) { return formatNilai(v, cfg.satuan); } }
        },
        y: {
          grid: { display: false },
          ticks: { color: TEKS }
        }
      };
    }
    return {
      x: {
        grid: { display: false },
        ticks: { color: TEKS, maxRotation: 0, autoSkip: true }
      },
      y: {
        beginAtZero: true,
        grid: { color: GARIS },
        ticks: { color: TEKS, callback: function (v) { return formatNilai(v, cfg.satuan); } }
      }
    };
  }

  function buatOpsi(cfg) {
    var kurangiGerak = window.matchMedia && window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    return {
      responsive: true,
      maintainAspectRatio: false,
      animation: kurangiGerak ? false : { duration: 400 },
      plugins: {
        legend: { display: false },
        tooltip: {
          callbacks: {
            label: function (ctx) {
              return formatNilai(ctx.parsed[cfg.horizontal ? "x" : "y"], cfg.satuan);
            }
          }
        }
      },
      scales: sumbuNilai(cfg)
    };
  }

  function gambar(id, cfg) {
    var data = bacaData(id);
    if (!data) {
      return;
    }
    var kanvas = document.querySelector('[data-chart-canvas="' + id + '"]');
    if (!kanvas) {
      return;
    }
    var wadah = kanvas.closest("[data-chart-box]");
    var fallback = document.querySelector('[data-chart-fallback="' + id + '"]');
    var sorot = typeof data.highlight === "number" ? data.highlight : -1;
    if (wadah) {
      wadah.hidden = false;
    }
    try {
      var dataset = cfg.type === "line" ? {
        data: data.values,
        borderColor: HIJAU,
        backgroundColor: "rgba(11, 107, 58, 0.12)",
        fill: true,
        tension: 0.25,
        pointRadius: 4,
        pointBackgroundColor: HIJAU
      } : {
        data: data.values,
        backgroundColor: warnaBar(data.values.length, sorot),
        borderRadius: 6,
        maxBarThickness: cfg.horizontal ? 24 : 36,
        borderSkipped: false
      };

      new window.Chart(kanvas.getContext("2d"), {
        type: cfg.type || "bar",
        data: {
          labels: data.labels,
          datasets: [dataset]
        },
        options: buatOpsi(cfg)
      });
      if (fallback) {
        fallback.hidden = true;
      }
      kanvas.setAttribute("role", "img");
      kanvas.setAttribute("aria-label", "Grafik " + cfg.label + (data.total ? ", total " + data.total : ""));
    } catch (err) {
      if (wadah) {
        wadah.hidden = true;
      }
      if (fallback) {
        fallback.hidden = false;
      }
    }
  }

  function mulai() {
    if (typeof window.Chart === "undefined") {
      return;
    }
    Object.keys(KONFIGURASI).forEach(function (id) {
      gambar(id, KONFIGURASI[id]);
    });
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", mulai);
  } else {
    mulai();
  }
})();
