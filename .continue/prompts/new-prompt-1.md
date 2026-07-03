---
name: Stark-Layer-Init
description: Clean Architecture katmanlarını hızlıca oluştur
invokable: true
---

Verilen iş tanımına göre yeni bir "Domain" özelliği için gerekli olan klasör ve dosya iskeletini (Structlar, Interface, Repository ve Handler taslakları) oluştur.

Kurallar:
1. Domain (model), Repository (interface+implementasyon), Service ve Handler katmanlarını net bir şekilde ayır.
2. Go'nun `interface` tabanlı mimarisini kullan.
3. Her katman için gereken dosyaları ve importları taslak olarak hazırla.
4. "Stark-Architecture" kurallarına sadık kal.