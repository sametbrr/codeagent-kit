[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

# codeagent-kit

Makinedeki CodeAgent araçlarını bulur, kurar ve tek raporda gösterir: CodeAgent Sync, CodeAgent Router ve Prompt Architect.

> 🇬🇧 For English see [README.md](README.md)

---

## Hızlı Başlangıç

```bash
git clone https://github.com/sametbrr/codeagent-kit && cd codeagent-kit
make install        # ~/.local/bin içine codeagent-kit ve cakit olarak derler
cakit doctor        # neler kurulu
cakit setup         # ne ekleneceğini seç
```

```text
Modules
  ✓ sync             CodeAgent Sync    0.3.1     binary
  - router           CodeAgent Router  not installed
  ✓ prompt-architect Prompt Architect  4.1.0     plugin · in claude-code, codex

Apps
  ✓ claude-code  Claude Code  2.1.353   installed
  ...
```

Bu erken bir sürüm: makineyi inceler ve modül kurar. Ajan uygulamalarına bağlanma ve görev çalıştırma henüz yok.

---

## Özellikler

- **Modül keşfi** — [CodeAgent Sync](https://github.com/sametbrr/codeagent-sync), CodeAgent Router ve [Prompt Architect](https://github.com/sametbrr/prompt-architect) modüllerini sürümleri ve kurulum biçimleriyle (binary, eklenti ya da skill) bulur.
- **Uygulama keşfi** — Claude Code, Codex, Antigravity ve T3 Code'un kurulu olup olmadığını bildirir.
- **Modül kurulumu** — `setup` ve `add`, komutları gösterip onay aldıktan sonra her modülün kendi kurucusunu çalıştırır. `remove` yalnızca kit'in kurduğunu geri alır, modülün ayarlarını ve verisini korur.
- **Her modül tek başına çalışır** — kit bulduğu birleşimi raporlar; hiçbir modül bir diğerini gerektirmez.
- **Modül sözleşmesi** — her modülün uygulayabileceği küçük bir manifest ile JSON istek ve yanıt biçimi. Bkz. [docs/contract.md](docs/contract.md).
- **JSON raporu** — `doctor --json` aynı raporu başka programlar için yazdırır.

---

## Gereksinimler

- Derlemek için Go 1.26 veya üstü (yalnızca standart kütüphane)
- Modül kurmak için: CodeAgent Sync için npm, CodeAgent Router için Go, Prompt Architect için Claude Code ya da Codex

---

## Kurulum

```bash
make install
```

`codeagent-kit` komutunu `~/.local/bin` içine derler ve yanına `cakit` kısa adını bağlar. Başka bir yere kurmak için `INSTALL_DIR` değişkenini ayarla.

### Kaldırma

```bash
rm ~/.local/bin/codeagent-kit ~/.local/bin/cakit
```

`~/.codeagent-kit/` (kit'in neyi kurduğunun kaydı ve kayıtlı modül manifestleri) yerinde kalır. Modüller kurulu kalır; kaldırmak istiyorsan önce `cakit remove` çalıştır.

---

## Kullanım

```bash
cakit doctor                      # bu makinede bulunan modüller ve uygulamalar
cakit doctor --json               # aynı rapor, JSON olarak
cakit setup                       # paket ya da modül seç, sonra kur
cakit setup --bundle developer    # router + prompt-architect (full, sync'i de ekler)
cakit add router                  # tek modül kur
cakit remove router               # kit'in yaptığı kurulumu geri al
cakit version
```

`setup`, `add` ve `remove` çalıştıracakları komutları yazdırır ve çalıştırmadan önce sorar. `--dry-run` yalnızca yazdırır; `--yes` soruyu atlar ve terminal yokken zorunludur. Zaten kurulu modüle dokunulmaz, yarıda kalan kurulum geri alınır.


`doctor` sorun bulmazsa 0, bozuk bir modül manifesti gibi bir sorun bildirirse 1 ile çıkar. Bilinmeyen komut ya da argüman 2 ile çıkar.

---

## Katkıda Bulunma

```bash
git clone https://github.com/sametbrr/codeagent-kit
cd codeagent-kit
make test
make build          # bin/codeagent-kit
```

---

## Lisans

MIT — bkz. [LICENSE](LICENSE).
