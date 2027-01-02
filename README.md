<img src="belgeler/logo.png" alt="Kadran logosu" width="160">

# Kadran

[English](README.en.md) · [Linux sürümü](linux/README.md)

## Bilgisayarının anlık değerleri elinin altında

Kadran, Windows ve Linux bilgisayarının sıcaklık, yük, güç ve oyunlardaki FPS'ini yan ekranda veya aynı ağdaki tablet ya da telefonunda canlı izlemeni sağlayan donanım izleme panelidir.

Windows bilgisayarının sıcaklık, yük ve FPS gibi değerlerini aynı ağdaki tabletten ya da telefondan izlemek için ortaya çıkan bir panel.

![Kadran ekranı, örnek veriyle](belgeler/ekran.png)

## Özellikler

- **İşlemci ve ekran kartı:** Yük, sıcaklık, saat hızı, güç ve fan değerlerini son 2 dakikanın grafiğiyle görürsün.
- **Oyunda FPS:** Anlık FPS, kare süresi, ortalama ve en düşük değer, oyun başlayınca kendiliğinden gelir.
- **Anlık güç:** Bilgisayarının o an yaklaşık kaç watt çektiğini gösterir.
- **AMD X3D desteği:** 3D V-Cache çekirdeklerini ve işlemcinin sıcaklık sınırını ayrıca gösterir.
- **NVIDIA CUDA:** NVIDIA kartı kendisi algılar. CUDA sürümünü, çekirdek sayısını, CUDA kullanan programları ve kartı ne kadar kullandıklarını gösterir.
- **Görünümü senin:** Arka planı, kart renklerini ve kartların yerini değiştir. Kendi fotoğrafını da koyabilirsin.
- **Her cihazda aynı:** Ayarların bilgisayarında durur. Telefonun kart sırası ayrı saklanır.
- **11 dil:** Panel, tarayıcının dilinde açılır.

Panel 11 dilde: Türkçe, English, Deutsch, Français, Español, Русский, Azərbaycanca, 中文, 日本語, 한국어, हिन्दी.

## Nasıl çalışır

1. Zip dosyasını [indir](https://github.com/isibilir/kadran/releases/latest), bir klasöre çıkar ve Kadran-Setup.exe'yi aç.
2. Kadran.exe'yi başlat. Pencerede bir adres yazar.
3. Adresi tabletinin tarayıcısında aç ve tam ekran yap.

Linux'taki adımlar [Linux sayfasında](linux/README.md).

## Gerekenler

Windows 10 ya da 11, bir de bilgisayarla aynı ağda tablet veya telefon.

Kadran değerleri okumak için şu programları kullanır. Bu depoda yoklar, kurulum sana sorup kendi sayfalarından indirir:

| Program | Ne için | Lisans |
|---|---|---|
| [PawnIO](https://github.com/namazso/PawnIO.Setup) | İşlemci sıcaklığını okuyan Windows sürücüsü | GPL 2.0 |
| [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) | Sıcaklık, yük, fan gibi değerler | MPL 2.0 |
| [PresentMon](https://github.com/GameTechDev/PresentMon) | Oyunlarda FPS (isteğe bağlı) | MIT |

## Kurulum

`Kadran-Setup.exe` dosyasını aç. LibreHardwareMonitor ya da PresentMon bilgisayarında yüklüyse **Bende var**'a basıp klasörünü göster ve içindeki programı seç. Sonra **Kur**'a bas, eksik olanlar indirilir.

Windows ağ profilin **Özel** olmalı (Ayarlar > Ağ ve İnternet), ortak ağda tablet bağlanamaz.

![Kurulum penceresi](belgeler/kurulum.png)

Programlar henüz dijital olarak imzalı değil, o yüzden Windows "Bilgisayarınızı korudu" diye uyarabilir. **Ek bilgi > Yine de çalıştır** ile açılır. Kendin derlemek istersen, aşağıda anlatıyor.

Kadran, klasörünü gösterdiğin LibreHardwareMonitor'un web sunucusunu açar ama adres, port ve parola ayarlarına dokunmaz. İndirilen programlar `araclar` klasöründe durur. PawnIO sürücü olduğu için Windows'a kurulur.

## Kullanım

Masaüstündeki Kadran kısayolunu aç ve yönetici iznine **Evet** de. Pencerede `http://192.168.1.20:8090` gibi bir adres yazar. Onu tabletin tarayıcısında aç, sağ üstteki düğmeyle tam ekran yap.

Pencereyi kapatınca Kadran saatin yanında çalışmaya devam eder. Tamamen kapatmak için oradaki simgeye sağ tıklayıp **Kadran'ı kapat**'ı seç. LibreHardwareMonitor ve PresentMon da onunla birlikte kapanır. LibreHardwareMonitor'u Kadran'dan önce sen açtıysan açık kalır.

### Görünümü değiştirmek

Sağ üstteki çarktan arka planı, kart rengini ve saydamlığı seçersin. Arka plana kendi fotoğrafını da koyabilirsin.

**Kartları düzenle** ile kartları sürükler, göz simgesiyle gizlersin. Bir değer yanlış geliyorsa üstüne dokunup doğru sensörü seç. FPS kartı normalde yalnızca oyun sürerken görünür, yerini bu ekrandan ayarlarsın. Kartlara hiç dokunmadıysan yatay ekranda fanların yerine geçer.

Bu ayarlar bilgisayarda `araclar/ayarlar.json` dosyasında tutulur, yani tablette değiştirdiğin renk telefona da gelir. Telefonun kart sırası ve her cihazın dili ayrıdır.

### Watt değeri nereden geliyor

İşlemci ve ekran kartı sensörden okunur. Diğer parçaların çoğunda sensör olmadığı için onlara tipik değerler eklenir, toplamın başındaki ≈ işareti bundan. Dökümü görmek ve kasandaki fan sayısını girmek için değere dokun.

| Parça | Eklenen |
|---|---|
| NVMe disk | kullanıma göre 1-8 W |
| SATA SSD | kullanıma göre 0,5-4 W |
| Sabit disk | kullanıma göre 5-9 W |
| Bellek | modül başına 3 W |
| Anakart | 30 W |
| Fan | tanesi 2 W |
| Güç kaynağı kaybı | %90 verim varsayılır |

Monitör ve USB'ye takılı cihazlar hesapta yok. Güç kaynağın kendi ölçümünü veriyorsa tahmin yerine o kullanılır. Tahmin görmek istemiyorsan "Yalnızca ölçülen değerleri göster"i işaretle.

### Oyunlar nasıl tanınıyor

Steam, Epic, Riot, Xbox, GOG, Ubisoft, EA ve Rockstar klasörlerinden açılan oyunlar tanınır. Başka yerdeki bir oyun da tam ekransa ve FPS geliyorsa oyun sayılır.

Video ve 3D tarafında Premiere Pro, After Effects, DaVinci Resolve, VEGAS Pro, CapCut, Filmora, Kdenlive, Shotcut, OpenShot, Media Composer, Media Encoder, HandBrake, FFmpeg, StaxRip, Blender, 3ds Max, Maya, Cinema 4D, Houdini, ZBrush, KeyShot, Unreal Editor, Unity, SketchUp, Rhino, SOLIDWORKS, Lumion ve Twinmotion listede. Listede olmayan programların adı tablete gönderilmez.

Kadran programın adına, dosya yoluna ve işlemci kullanımına bakar. NVIDIA kartlarda hangi programların CUDA kullandığını ve kartı ne kadar kullandıklarını da okur. Bunun için listedeki video ve 3D programlarının CUDA'yı yükleyip yüklemediğine bakar, oyunlara dokunmaz.

## Sorun çıkarsa

| Sorun | Çözüm |
|---|---|
| Tablet sayfayı açamıyor | Ağ profili "Özel" olmalı. Misafir Wi-Fi'sinden bağlanılmaz. |
| Sıcaklık boş | `Kadran-Setup.exe` ile PawnIO'yu kur, Kadran'ı yeniden başlat. |
| FPS çıkmıyor | Oyun tam ekran ya da kenarlıksız olmalı. Nedeni "Sensörler" listesinin başında yazar. |
| "Web sunucusuna ulaşılamıyor" | Açık olan LibreHardwareMonitor'u kapat, Kadran'ı yeniden başlat. |
| Oyun, Kadran açıkken başlamıyor | Hile koruması sürücüyü engelliyor olabilir. Kadran'ı kapatıp dene. |

## Sık sorulanlar

**Tablete uygulama kurmam gerekiyor mu?** Hayır, bir tarayıcı yeter.

**Evin dışından açabilir miyim?** Hayır. Kadran yalnızca aynı yerel ağdaki cihazlara açıktır.

**Watt değeri kesin mi?** İşlemci ve ekran kartı ölçülür, kalanı tahmin edilir. Kesin değer için farklı bir yol bulmanız gerekir.

**FPS neden görünmüyor?** Oyun tam ekran ya da kenarlıksız pencerede olmalı.

**Hangi programları kullanıyor?** Kurulum, onayını alıp PawnIO, LibreHardwareMonitor ve PresentMon'u resmi sayfalarından indirir. PresentMon isteğe bağlıdır.

## Gizlilik

Kadran hiçbir sunucuya veri göndermez. İhtiyaç duyduğu yan programlar ile ilgili lütfen o programların gizlilik bilgilerine/sayfalarına göz atınız. Hesap, reklam ve analiz aracı yoktur. Değerler yalnızca yerel ağında görünür. Panelde parola olmadığı için güvendiğin ağda kullanılması önerilir!

Gizlilik politikası: https://isibilir.io/privacy/

## Güvenlik

Aynı ağdaki herkes değerleri, oynadığın oyunun adını ve koyduğun arka plan fotoğrafını görebilir, görünümü de değiştirebilir. Görünüm dışında bilgisayarda bir şey değiştiremezler.

Yerel ağın dışından gelen bağlantılar reddedilir. Kurulumun indirdiği dosyalar SHA-256 özetiyle kontrol edilir. Yönetici izni sensörleri ve FPS'i okumak için gerekiyor.

## Kaldırma

Kadran'ı kapat, klasörünü ve masaüstü kısayolunu sil. Güvenlik duvarı iznini kaldırmak için yönetici olarak açtığın komut istemine şunu yaz:

```
netsh advfirewall firewall delete rule name="Kadran"
```

PawnIO'yu da istemiyorsan Windows'un **Yüklü uygulamalar** listesinden kaldır.

## Kaynaktan derleme

Windows'un içindeki C# derleyicisi yetiyor, bir şey kurman gerekmez:

```
powershell -ExecutionPolicy Bypass -File kaynak\derle.ps1
```

C# kaynağı `kaynak` klasöründe, panel `uygulama/panel.html` dosyasında. Paneli bilgisayara bağlanmadan denemek için `panel.html?demo` adresini aç, örnek veriyle çalışır.

Yeni dil eklemek istersen pencere metinleri `uygulama/diller.txt`, panel metinleri `panel.html` içindeki `DILLER` tablosunda. Bir dili kopyalayıp kodunu değiştir ve satırları çevir.

## Lisans

Kadran'ı [isibilir.io](https://isibilir.io) yaptı, lisansı [MIT](LICENSE). Paneldeki Barlow yazı tipi [SIL Open Font License 1.1](lisanslar/Barlow-OFL.txt) ile geliyor.
