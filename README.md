# **R.I.S.K Go Language Learning Journey**

Bu repository 19 Noyabr tarixindən başlayaraq Go proqramlaşdırma dilini sistemli şəkildə öyrənməyimi əks etdirir. Hər həftə müxtəlif konseptləri öyrənərək mini layihələr, kiçik laboratoriya tapşırıqları və real kod nümunələri ilə biliklərimi möhkəmləndirmişəm. Aşağıda həftəlik öyrənmə reportları, mövzular və kodların strukturu göstərilmişdir.

---

## 🚀 **Öyrəndiyim Mövzular**

* Go quraşdırılması, modul sistemi və layihə strukturu
* Dəyişənlər, tiplər, const, var, inferred declaration
* Array, Slice, Map və onların daxili işləmə prinsipləri
* Control Structures: if-else, switch, for və range dövrləri
* Functions + Return Values
* Multiple return values
* Named return values
* Pointer-lər və yaddaş anlayışı
* Struct-lar və məlumat modelləşdirməsi
* Struct metodları (value & pointer receivers)
* File I/O və Error Handling (in progress)

---

# 📘 **Weekly Learning Reports**

---

## **📅 19 November – 28 November**

Bu həftə ərzində Go proqramlaşdırma dilinin əsas konseptlərini öyrəndim. İlk olaraq Go-nun qurulması, `go mod init` komandası ilə layihə strukturunun yaradılması, `go run`, `go build`, `go fmt` kimi komandaların funksiyalarını başa düşdüm. GOPATH və GOROOT kimi mühüm environment variable’ların rolunu araşdırdım.

Daha sonra dəyişənlər, `const`, `var`, `:=`, `int/string/bool/float32` kimi əsas tipləri və typed vs inferred declaration fərqlərini öyrəndim. Kiçik kalkulyator tətbiqi ilə bu mövzunu praktikada tətbiq etdim.

Ardınca array-lər, slice-lar və map-larla işlədim: array-lərin sabit ölçülü olduğunu, slice-ların dinamik genişləndiyini, `append`, `len`, `cap` kimi funksionallıqları araşdırdım. Map-lardan istifadə edərək key-value strukturlarını, sürətli lookup əməliyyatlarını, algoritmik suallar və word counter lab tapşırığını icra etdim.

Control structures-da isə `if-else`, `switch`, klassik və range-li for dövrlərini öyrəndim. Switch-in Go-da break tələb etməməsi və istifadəsini FizzBuzz tapşırığı ilə gücləndirdim. Hal-hazırda funksiyalar mövzusundayam və əvvəlki mövzuları tam şəkildə mənimsəmişəm. Bütün kodları GitHub reposundan əldə edə bilərsiniz.

---

## **📅 1 December – 8 December**

Bu həftə Go-da funksiyalar və onların geri dönüş dəyərləri mövzusunu öyrəndim. Funksiyaların tanımlanması, parametrlərin və return tiplərinin göstərilməsi kimi əsas anlayışları mənimsədim. Daha sonra multiple return values xüsusiyyətini araşdırdım — Go-da funksiyaların bir neçə dəyəri eyni anda qaytara bilməsi praktiki tətbiqlərdə, xüsusilə də error handling-də çox səmərəli oldu.

Named return values anlayışını öyrəndim; burada geri qaytarılacaq dəyişənlər əvvəlcədən adlandırılır və return ifadəsi boş şəkildə istifadə edilir. Lab tapşırığı olaraq slice-dakı minimum və maksimum dəyərləri qaytaran funksiya yazdım.

Həftənin davamında pointer-lərlə iş və struct mövzularını öyrəndim. `&` və `*` operatorları ilə referencing/dereferencing məntiqini başa düşdüm və öz custom struct-larımı yaratdım. Bu həftə həmçinin struct metodlarını öyrəndim — value receiver və pointer receiver fərqlərini praktiki şəkildə tətbiq etdim. Məsələn, Student struct-ı üçün `getAge()` (value receiver) və `setAge()` (pointer receiver) metodlarını yazdım. Struct-u pointer ilə funksiyaya ötürərək dəyişikliklərin yadda qalmasını təmin etdim.

Hal-hazırda File I/O & Error Handling mövzusundayam və əvvəlki mövzuları tam şəkildə mənimsəmişəm. Bütün kodlar repositoriyada saxlanılır.
