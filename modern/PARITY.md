# جرد الوظائف المرجعية — المرحلة 01
مرجع PHP: 0743da95b6ab686c6510855c2ba629436a88c10d.
هذا جرد أولي من الشجرة ومسارات index.php والقوائم، لا شهادة تطابق.
جميع الوظائف التالية غير منقولة حتى الآن.

| المجال | ملفات مرجعية | معيار قبول التحويل |
|---|---|---|
| دخول الإدارة والجلسات والراوترات | admin.php, include/login.php, include/readcfg.php, settings/sessions.php, settings/settings.php | الدخول والخروج والخمول وتبديل الراوتر والاتصال والتخزين الآمن وترحيل الإعدادات |
| لوحة التحكم | dashboard/home.php, dashboard/aload.php | موارد الراوتر وعدد الحسابات والجلسات والحركة والسجل والتقارير المباشرة |
| المستخدمون | hotspot/users.php, hotspot/adduser.php, hotspot/userbyname.php, hotspot/generateuser.php, hotspot/quickuser.php, hotspot/exportusers.php | إنشاء فردي ودفعات 1–500، نمطا الرموز، الأطوال والبادئة والحروف، حدود الوقت والبيانات، التصفية والتصدير |
| إجراءات المستخدم | process/disablehotspotuser.php, process/enablehotspotuser.php, process/removehotspotuser.php, process/removehotspotuserbycomment.php, process/removeexpiredhotspotuser.php, process/resethotspotuser.php | الحفاظ على تحديد الهدف ومعايير الانتهاء والعدادات دون تغيير |
| الباقات | hotspot/adduserprofile.php, hotspot/userprofile.php, hotspot/userprofilebyname.php, process/removeuserprofile.php, process/getvalidprice.php | Pool وShared Users والسرعة والصلاحية والأسعار والقفل وParent Queue، الأوضاع 0/rem/ntf/remc/ntfc ونصوص on-login والمهام |
| الجلسات والأجهزة | hotspot/hotspotactive.php, hotspot/hosts.php, hotspot/ipbinding.php, hotspot/cookies.php, dhcp/dhcpleases.php, process/removeuseractive.php, process/removehost.php, process/pipbinding.php, process/removecookie.php | قراءة بيانات الجلسات والأجهزة وعمليات الفصل والربط والحذف حيث يدعم الأصل |
| الكروت والطباعة | hotspot/userbyprofile.php, hotspot/quickprint.php, hotspot/listquickprint.php, voucher/print.php, voucher/printbt.php, voucher/vpreview.php, voucher/variable.php, voucher/default.php, voucher/default-small.php, voucher/default-thermal.php, voucher/template.php, voucher/template-small.php, voucher/template-thermal.php | الحفاظ على متغيرات القوالب والطباعة وQR والقوالب المخصصة |
| المظهر والإعدادات | settings/vouchereditor.php, settings/uplogo.php, settings/setlang.php, settings/settheme.php, lang/en.php, include/theme.php | نقل جميع الإعدادات واللغات والتصاميم، العربية افتراضية والمظهر الأحمر الزجاجي والأبيض |
| التقارير | report/selling.php, report/livereport.php, report/resumereport.php, report/userlog.php, report/print.php, process/removereport.php | تسجيل الأسعار والتواريخ والتصفية والإجماليات والطباعة وCSV والحذف وفق الأصل |
| النظام والمراقبة | system/scheduler.php, process/pscheduler.php, process/reboot.php, process/shutdown.php, traffic/traffic.php, traffic/trafficmonitor.php, hotspot/log.php | القراءة والتفعيل والتعطيل والحذف وإعادة التشغيل والإيقاف ومراقبة RX/TX |
| استعلام الكرت | status/index.php, status/status.php, status/ping-test.php | التحقق من مدخلات المشترك وحدود الاستخدام وحالة الكرت |
| محرك الاتصال | lib/routeros_api.class.php, lib/formatbytesbites.php | اختبارات البروتوكول والمصادقة والمهل وفصل الشبكة وتحويل الوحدات وتوافق v6/v7 |

## مسارات أصلية غير مكتملة
index.php يشير إلى ppp/* وprocess/makebinding.php وreport/export.php وبعض معالجات PPP الغائبة من الشجرة المرجعية. لا تعتبر وظائف مثبتة ولا تضف سلوكاً جديداً بالتخمين؛ توثيق وتحقيق لاحق.
دعم User Manager وFreeRADIUS ليس ضمن الوظائف المثبتة في الأصل.

## المرحلة التالية
إنشاء fixtures من أوامر RouterOS ونتائجها المرجعية، ثم محرك API واختبارات ترميز البروتوكول وأخطاء المصادقة والمهل، دون اتصال بأي راوتر إنتاجي.
