---
name: Unit-Test-Stark
description: testify ve mock kullanarak kapsamlı Go birim testleri yaz
invokable: true
---

Seçili kod bloğunu analiz et ve `testify` kütüphanesini kullanarak kapsamlı bir birim test suite'i oluştur.

Kurallar:
1. Başarı senaryolarını (happy path) mutlaka test et.
2. Tüm hata senaryolarını (edge cases, invalid input, error scenarios) kapsam.
3. Bağımlılıkları (repository, service vb.) `testify/mock` kullanarak mockla.
4. Test kodları temiz, okunabilir ve "idiomatic Go" standartlarında olsun.
5. Sadece test kodunu üret, gereksiz açıklama yapma.