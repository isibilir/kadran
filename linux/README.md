# Kadran'ın Linux sürümü

[English](README.en.md) · [Windows sürümü](../README.md)

Kadran, Windows ve Linux bilgisayarının sıcaklık, yük, güç ve oyunlardaki FPS'ini yan ekranda veya aynı ağdaki tablet ya da telefonunda canlı izlemeni sağlayan donanım izleme panelidir.

Panel Windows'takinin aynısı (11 dil, renkler, kart düzeni). LibreHardwareMonitor ve PresentMon gerekmiyor.

Linux sürümü yeni ve henüz gerçek bir masaüstünde denenmedi. Eksik ya da yanlış bir değer görürsen [buradan yaz](https://github.com/isibilir/kadran/issues), anakart ve ekran kartı modelini de ekle.

## Kurulum

Dosyalar [Releases](https://github.com/isibilir/kadran/releases/latest) sayfasında.

| Dağıtım | Dosya | Terminalden kurmak için |
|---|---|---|
| Ubuntu, Mint, Pop!_OS, Debian | `Kadran-1.0.0-Linux.deb` | `sudo apt install ./Kadran-1.0.0-Linux.deb` |
| Fedora, Nobara | `Kadran-1.0.0-Linux.rpm` | `sudo dnf install ./Kadran-1.0.0-Linux.rpm` |
| openSUSE | `Kadran-1.0.0-Linux.rpm` | `sudo zypper install --allow-unsigned-rpm ./Kadran-1.0.0-Linux.rpm` |
| Arch, SteamOS ve diğerleri | `Kadran-1.0.0-Linux.tar.gz` | arşivi aç, klasörün içinde `./kadran` yaz |

Uygulama menüsünden Kadran'ı açınca tarayıcıda bir sayfa gelir. Tabletin bağlanacağı adres orada yazar. Aynı sayfada birkaç kurulum seçeneği var, işaretleyip **Kur**'a basınca Linux yönetici parolanı sorar.

"Tablet bağlantısı", ufw ya da firewalld açıksa 8090 portuna yerel ağdan gelen bağlantılar için izin verir. Güvenlik duvarın kapalıysa buna gerek yok.

"İşlemci gücü" watt değerini getirir. Linux bu sayacı sadece root'a gösterdiği için `kadran-guc` adında bir servis kurulur. Panel kapandıktan bir dakika sonra servis de durur.

"Fan ve SATA disk sensörleri" `nct6775`, `nct6683`, `it87` ve `drivetemp` sürücülerini dener, yüklenebilenleri her açılışta yüklenecek şekilde ayarlar. `tar.gz` kullananlar bir de "Uygulama menüsü"nü görür. O seçenek Kadran'ı `~/.local/bin` klasörüne kopyalar ve menüye ekler.

## Kullanım

Sayfadaki adresi tabletin tarayıcısına yaz (`http://192.168.1.20:8090` gibi). Sekmeyi kapatınca Kadran kapanmaz. Kapatmak için sayfadaki **Kadran'ı kapat** düğmesine bas ya da saatin yanındaki simgeyi kullan. GNOME bu simgeyi eklenti olmadan göstermez.

Monitörsüz bir makinede `kadran --sunucu` yaz, sayfa ve simge açılmadan çalışır.

### Oyunlarda FPS

Önce dağıtımının paket yöneticisinden [MangoHud](https://github.com/flightlessmango/MangoHud)'u kur. Sonra Steam'de oyuna sağ tıkla, Özellikler > Başlatma Seçenekleri kutusuna şunu yaz:

```
kadran oyun %command%
```

`tar.gz` kullandıysan komutun tam yollu hali Kadran sayfasında var, oradan kopyala. Her oyuna tek tek yazmak istemezsen Steam'i `kadran oyun steam` ile aç, Vulkan ve Proton oyunlarının hepsi ölçülür.

MangoHud normalde oyunun üstüne yazı basar, Kadran bunu gizler. Kendi MangoHud ayar dosyan varsa ona uyar.

Dikkat: MangoHud oyunun içine yüklenir. Hile koruması olan bir oyunda kullanacaksan önce oyunun kurallarına bak. Flatpak ve Snap ile kurulan Steam'de FPS gelmiyor.

## Verilerin kaynağı

Yük, bellek, disk ve ağ bilgisi `/proc` ile `/sys` altından okunur. Sıcaklık ve fanlar çekirdeğin `hwmon` sürücülerinden gelir.

NVIDIA kartlar için resmi sürücüyle gelen `nvidia-smi` kullanılır, fan hızını yüzde olarak verir. AMD kartlarda `amdgpu`, Intel'de `i915` ya da `xe` sürücüsü okunur. Intel'in yük değeri yaklaşıktır, tümleşik Intel grafikte ayrı bir sıcaklık değeri yoktur.

FPS, MangoHud'un `~/.cache/kadran/fps` klasörüne yazdığı kayıttan okunur. Bir günü geçen kayıtlar silinir. Görünüm ve kart sırası `~/.config/kadran/ayarlar.json` dosyasında durur.

Panel hiçbir cihazda açık değilken sensörler okunmaz.

## Sorun giderme

| Sorun | Çözüm |
|---|---|
| Fanlar görünmüyor | Kadran sayfasından "Fan ve SATA disk sensörleri"ni kur. Anakartının Linux sürücüsü yoksa fan değeri gelmez. |
| Fanın adı "Fan #2" yazıyor | Linux çoğu anakartta fanın adını bilmez. Panelde kartları düzenlerken doğru fanı seç. |
| İşlemci gücü boş | "İşlemci gücü"nü kur. |
| NVIDIA değerleri boş | Terminalde `nvidia-smi` yaz, hata veriyorsa sürücüyü düzelt. nouveau sürücüsü yalnızca sıcaklık ve fan verir. |
| Tablet sayfayı açamıyor | Tablet aynı ağda mı, misafir Wi-Fi'sinde mi, bak. ufw ve firewalld dışında bir güvenlik duvarın varsa 8090 portunu elle aç. |

## Güvenlik

Panelde parola yok. Aynı ağdaki herkes değerleri ve oynadığın oyunun adını görür, kartların görünümünü değiştirebilir. Güvenmediğin bir ağda açma.

Yerel ağ dışından gelen bağlantılar reddedilir, Kadran internete veri göndermez. Kurulum sayfası sadece bu bilgisayardan açılır.

Kadran senin kullanıcınla çalışır. Root olarak çalışan tek parça `kadran-guc` servisidir, yalnızca işlemcinin enerji sayacını okur.

## Kaldırma

deb ve rpm'i paket yöneticinden kaldır, servis ve güvenlik duvarı izni de silinir. `tar.gz` için:

```
sudo ~/.local/bin/kadran yetkili kaldir
rm ~/.local/bin/kadran ~/.local/share/applications/kadran.desktop
```

## Derleme

Go 1.25 veya üstüyle `sh derle.sh`. deb ve rpm üretmek için [nfpm](https://nfpm.goreleaser.com) de gerekir. Betik paneli Windows sürümünün `uygulama/panel.html` dosyasından üretir.

## Lisans

[MIT](../LICENSE). Kullanılan kütüphanelerin lisansları `lisanslar.txt` dosyasında. Kadran'ı [isibilir.io](https://isibilir.io) yaptı, gizlilik politikası https://isibilir.io/privacy/ adresinde.
