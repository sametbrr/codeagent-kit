[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

# codeagent-kit

Makinedeki CodeAgent araçlarını bulur, kurar ve ajan uygulamalarına bağlar: CodeAgent Sync, CodeAgent Router ve Prompt Architect.

> 🇬🇧 For English see [README.md](README.md)

---

## Hızlı Başlangıç

```bash
curl -fsSL https://raw.githubusercontent.com/sametbrr/codeagent-kit/main/install.sh | sh   # codeagent-kit ve cakit, ~/.local/bin içine
cakit doctor        # neler kurulu
cakit setup         # ne ekleneceğini seç
cakit connect claude-code
cakit plan "Add a search filter"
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

Bu erken bir sürüm. Görev çalıştırma ve model kataloğu CodeAgent Router özellikleridir; kit bu komutları ona iletir.

---

## Özellikler

- **Modül keşfi** — [CodeAgent Sync](https://github.com/sametbrr/codeagent-sync), CodeAgent Router ve [Prompt Architect](https://github.com/sametbrr/prompt-architect) modüllerini sürümleri ve kurulum biçimleriyle (binary, eklenti ya da skill) bulur.
- **Uygulama keşfi** — Claude Code, Codex, Antigravity ve T3 Code'un kurulu olup olmadığını bildirir.
- **Modül kurulumu** — `setup` ve `add`, komutları gösterip onay aldıktan sonra her modülün kendi kurucusunu çalıştırır. `remove` yalnızca kit'in kurduğunu geri alır, modülün ayarlarını ve verisini korur.
- **Uygulama bağlantısı** — `connect`, router skill'ini ve kit'in MCP sunucusunu Claude Code, Codex ya da Antigravity'ye ekler. Zaten var olan skill ya da sunucunun yerine yazmaz; `disconnect` yalnızca kendi eklediğini kaldırır.
- **Salt okunur MCP sunucusu** — uygulamalar `status`, `providers` ve `plan` araçlarını çağırabilir. Hiçbiri görev başlatmaz, sağlayıcıya bir şey göndermez.
- **Planlama** — `plan`, bir görevi hangi sağlayıcı, model ve eforun çalıştıracağını CodeAgent Router'a sorar.
- **Her modül tek başına çalışır** — kit bulduğu birleşimi raporlar; hiçbir modül bir diğerini gerektirmez.
- **Modül sözleşmesi** — her modülün uygulayabileceği küçük bir manifest ile JSON istek ve yanıt biçimi. Bkz. [docs/contract.md](docs/contract.md).
- **JSON raporu** — `doctor --json` aynı raporu başka programlar için yazdırır.

---

## Gereksinimler

- Kurulum betiği için macOS ya da Linux; Windows binary'leri sürümler sayfasında
- Modül kurmak için: CodeAgent Sync için npm, CodeAgent Router için curl (ya da Go), Prompt Architect için Claude Code ya da Codex
- Go 1.26 veya üstü yalnızca kaynaktan derlemek için gerekir (yalnızca standart kütüphane)

---

## Kurulum

```bash
curl -fsSL https://raw.githubusercontent.com/sametbrr/codeagent-kit/main/install.sh | sh
```

Sistemine uygun binary'yi son [sürümden](https://github.com/sametbrr/codeagent-kit/releases) indirir, sürümün sağlama toplamlarıyla doğrular, `codeagent-kit` komutunu `~/.local/bin` içine koyar ve yanına `cakit` kısa adını bağlar. Güncellemek için yeniden çalıştır. Başka bir yere kurmak için `INSTALL_DIR`, belirli bir sürüm için `VERSION=0.1.0` ayarla.

Kaynaktan derlemek için:

```bash
git clone https://github.com/sametbrr/codeagent-kit && cd codeagent-kit
make install
```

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
cakit connect codex               # uygulamaya router skill'i + MCP sunucusu
cakit disconnect codex            # yalnızca connect'in eklediğini kaldır
cakit status                      # modüller, uygulamalar ve sağlayıcı başına kota
cakit plan "Add a search filter"  # kim çalıştırmalı; hiçbir şey gönderilmez
echo "task" | cakit plan - --json # görev stdin'den, plan JSON olarak
cakit run "Explain api/client.go" # planı çalıştır; --write yoksa salt okunur
cakit tasks                       # kayıtlı görevler
cakit catalog show                # router'ın rol başına modelleri
cakit version
```

`setup`, `add`, `remove`, `connect` ve `disconnect` çalıştıracakları komutları yazdırır ve çalıştırmadan önce sorar. `--dry-run` yalnızca yazdırır; `--yes` soruyu atlar ve terminal yokken zorunludur. Zaten kurulu modüle dokunulmaz, yarıda kalan kurulum geri alınır.


Uygulamalar `claude-code`, `codex`, `antigravity` ve `t3-code`. T3 Code diğer üçünü çalıştırır ve onlardakini kullanır; bu yüzden onda bağlanacak bir şey yoktur. `run`, `tasks` ve `catalog` olduğu gibi CodeAgent Router'a iletilir; seçenekleri için onun README'sine bak. `plan`, `--risk`, `--only` ve `--skip` seçeneklerini router'a iletir; görevi alabilecek sağlayıcı yoksa 2 ile çıkar.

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
