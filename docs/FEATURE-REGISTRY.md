# Feature Registry — ERP

| Fitur | Status | Cakupan / catatan |
|---|---|---|
| Authentication | Tersedia | Token divalidasi oleh API POS Laravel; otorisasi role ERP masih perlu dirancang. |
| API Documentation | Tersedia | Halaman Swagger UI di `/api-docs`; memakai spesifikasi swaggo dan Try it out. |
| Supplier | Tersedia | CRUD per company; schema supplier digunakan bersama POS. |
| Customer | MVP tersedia lokal | Master customer B2B per company; kode unik per company, data pajak/kontak/alamat, aktif/nonaktif. Migration disimpan di repo POS dan belum dijalankan. |
| Branch | MVP tersedia lokal | ERP mengelola branch dalam company aktif melalui tabel bersama `branches`; kode tetap unik global, status dapat dinonaktifkan, penghapusan fisik tidak disediakan. Endpoint tulis POS tetap ada selama transisi. |
| Master Item ERP | MVP tersedia | List, search/filter kategori dan status, detail, tambah/edit, aktif/nonaktif. Company-scoped. |
| Saldo item | Tersedia di Stock | Saldo terkini ditampilkan per company, branch, dan item; nilai pembukaan disiapkan nol. |
| Category and Subcategory | MVP tersedia lokal | ERP mengelola kategori per company dan branch serta subcategory per category. Item mempertahankan `category_id` dan dapat memakai nullable `sub_category_id`; migration aditif disimpan di repo POS dan belum dijalankan. |
| Purchase Request (PR) | MVP tersedia lokal | Header/detail sesuai skema yang disetujui; memuat tanggal PR dan tanggal dibutuhkan (`req_date`); supplier dan branch per company, harga/kuantitas per item, total header dihitung dari detail; dapat diedit saat open atau dibatalkan. Migration belum dijalankan. |
| Purchase Order (PO) | MVP lokal | Satu PO bersumber dari satu PR melalui `ref_num`; PR dapat dipenuhi parsial, kuantitas tersisa dihitung per item, harga PO boleh berbeda, due date wajib. Header/detail dan migration POS tersedia; migration belum dijalankan. |
| Inventory ledger / stock card | MVP tersedia | Ringkasan saldo per branch dan rincian pergerakan; GR menambah stok pada HPP PO, POS mengurangi stok saat pembayaran pada moving average. |
| Goods Receipt (GR) | MVP tersedia | Penerimaan parsial dari satu PO; harga mengikuti PO, saat diposting saldo branch dan status penerimaan PO diperbarui. |
| Stock Adjustment | MVP tersedia lokal | Opening balance dan koreksi stok memakai header/detail; draft menyimpan snapshot kuantitas sistem, posting menolak snapshot usang, memperbarui `stock_period` dan mencatat non-zero movement ke `stock_card`; satu opening balance dapat diposting per item pada branch. HPP sementara menggunakan `items.cost_price` untuk selisih masuk/keluar sampai aturan akunting dibahas. Migration tersedia di repo POS dan belum dijalankan. |
| Sales Order | MVP tersedia lokal | Sales order B2B per company/branch/customer; harga unit disalin server-side dari selling price item dan tidak dapat diubah langsung, diskon baris/dokumen nominal; `total_amount` adalah jumlah setelah diskon baris dan `grand_total` setelah diskon dokumen; nama/alamat disimpan sebagai snapshot. Tidak melakukan reservasi atau perubahan saldo stok. Goods Delivery posted menghitung qty terkirim serta memperbarui status SO. Migration Customer/SO POS tersedia dan belum dijalankan. |
| Goods Delivery (GD) | MVP tersedia lokal | Posting langsung dan parsial dari satu Sales Order atau dispatch Stock Transfer; header memakai `ref_type`/`ref_num`, `branch_id` adalah branch asal. Posting atomik menolak stok kurang, mengurangi saldo branch dan mencatat HPP moving average; status SO diperbarui jika sumbernya SO. Detail hanya menyimpan item dan qty. Migration POS tersedia dan belum dijalankan. |
| Stock Transfer | MVP tersedia lokal | Transfer lintas branch mendukung beberapa dispatch parsial yang masing-masing membuat GD, serta beberapa receipt parsial per GD. Receipt menambah saldo branch tujuan dan memakai HPP dari stock card dispatch terkait. Draft dapat diedit/dibatalkan; setelah dispatch transfer tidak dapat diubah atau dibatalkan; status selesai setelah semua qty diterima. Header/detail transfer dan receipt; migration POS tersedia dan belum dijalankan. |
| Invoice | Belum dibuat | Scope pembayaran/accounting belum ditentukan. |
| Advanced item data | Rencana | Unit conversion, barcode, lot/batch, serial, expiry, non-stock/service. |

## Model produk terpadu

ERP dan POS merupakan satu sistem terpadu; mode POS-only tidak termasuk dalam cakupan produk. ERP menjadi pusat pengelolaan master bisnis dan POS berfokus pada transaksi serta mengonsumsi master melalui kontrak API sistem. Kepemilikan tiap master, endpoint konsumen, dan otorisasi perlu diselaraskan lintas repo sebelum perubahan implementasi.
