<?php
function load_locale($file) {
    require $file;
    unset($file);
    return get_defined_vars();
}
$root = dirname(__DIR__);
$en = load_locale($root . '/lang/en.php');
$ar = load_locale($root . '/lang/ar.php');
ksort($en); ksort($ar);
if (array_keys($en) !== array_keys($ar)) { fwrite(STDERR, "Locale keys differ\n"); exit(1); }
foreach ($ar as $key => $value) {
    if ($value === '' || !preg_match('//u', $value)) { fwrite(STDERR, "Invalid locale: $key\n"); exit(1); }
}
if ($ar['langid'] !== 'ar') exit(1);
foreach (array('css/mikhmon-ui.redglass.min.css', 'css/pace.redglass.css', 'css/arabic-rtl.css', 'js/mikhmon-ui.redglass.min.js', 'js/highcharts/themes/hc.redglass.js') as $path) {
    if (!is_file($root . '/' . $path)) { fwrite(STDERR, "Missing asset: $path\n"); exit(1); }
}
if (file_get_contents($root.'/js/mikhmon-ui.redglass.min.js') !== file_get_contents($root.'/js/mikhmon-ui.light.min.js')) { fwrite(STDERR, "Theme navigation behavior changed\n"); exit(1); }
echo "Localization and theme assets passed\n";
