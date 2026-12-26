package com.freecode.app;

import android.app.Activity;
import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.content.Context;
import android.os.Build;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.net.Uri;
import android.speech.RecognitionListener;
import android.speech.RecognizerIntent;
import android.speech.SpeechRecognizer;
import android.speech.tts.TextToSpeech;
import android.speech.tts.UtteranceProgressListener;
import android.speech.tts.Voice;
import android.webkit.JavascriptInterface;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.content.ContentProvider;
import android.content.ContentValues;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;
import android.util.Base64;
import android.webkit.MimeTypeMap;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

import org.json.JSONArray;
import org.json.JSONObject;

import java.util.ArrayList;
import java.util.List;
import java.util.Locale;

public class MainActivity extends Activity {
    private WebView web;
    private TextToSpeech tts;
    private SpeechRecognizer recognizer;
    private ValueCallback<Uri[]> fileCallback;
    private static final int REQ_SPEECH = 42;
    private static final int REQ_FILE = 43;
    private static final int REQ_SAVE_AS = 44;
    private static final int REQ_NOTIFICATIONS = 45;
    private static final String NOTIF_CHANNEL = "freecode_precisa";
    // Bytes aguardando o seletor "salvar como" (SAF) do Android.
    private byte[] pendingSaveBytes;
    private String pendingSaveName = "";
    private float voicePitch = 1.0f;
    private float voiceRate = 1.0f;
    private String voiceName = "";

    private String cleanForSpeech(String text) {
        if (text == null) return "";
        String clean = text.replaceAll("```[\\s\\S]*?```", " código na tela. ");
        if (clean.length() > 700) clean = clean.substring(0, 700);
        return clean;
    }

    private void applyVoice() {
        if (tts == null) return;
        tts.setPitch(voicePitch);
        tts.setSpeechRate(voiceRate);
        if (voiceName != null && !voiceName.isEmpty()) {
            try {
                for (Voice v : tts.getVoices()) {
                    if (v.getName().equals(voiceName)) { tts.setVoice(v); break; }
                }
            } catch (Exception ignored) { }
        }
    }

    public class Bridge {
        @JavascriptInterface
        public void speak(String text) {
            if (tts != null && text != null) {
                applyVoice();
                tts.speak(cleanForSpeech(text), TextToSpeech.QUEUE_FLUSH, null, "fc");
            }
        }
        // Modo Call: fala com tom/velocidade/voz escolhidos; avisa a tela ao terminar.
        @JavascriptInterface
        public void speakAs(String text, double pitch, double rate, String name) {
            voicePitch = (float) Math.max(0.3, Math.min(2.0, pitch));
            voiceRate = (float) Math.max(0.5, Math.min(1.8, rate));
            voiceName = name == null ? "" : name;
            if (tts != null && text != null) {
                applyVoice();
                int r = tts.speak(cleanForSpeech(text), TextToSpeech.QUEUE_FLUSH, null, "fccall");
                if (r == TextToSpeech.ERROR) js("window.__ttsDone && window.__ttsDone()");
            } else {
                js("window.__ttsDone && window.__ttsDone()");
            }
        }
        @JavascriptInterface
        public String listVoices() {
            JSONArray out = new JSONArray();
            if (tts != null) {
                try {
                    List<String> pt = new ArrayList<>();
                    List<String> other = new ArrayList<>();
                    for (Voice v : tts.getVoices()) {
                        String lang = v.getLocale() == null ? "" : v.getLocale().getLanguage();
                        if ("pt".equals(lang)) pt.add(v.getName());
                        else other.add(v.getName());
                    }
                    for (String n : pt) out.put(n);
                    for (String n : other) out.put(n);
                } catch (Exception ignored) { }
            }
            return out.toString();
        }
        @JavascriptInterface
        public void stopSpeak() { if (tts != null) tts.stop(); }
        @JavascriptInterface
        public void listen() {
            runOnUiThread(() -> {
                if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO)
                        != PackageManager.PERMISSION_GRANTED) {
                    requestPermissions(new String[]{android.Manifest.permission.RECORD_AUDIO}, 7);
                }
                Intent i = new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH);
                i.putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL,
                        RecognizerIntent.LANGUAGE_MODEL_FREE_FORM);
                i.putExtra(RecognizerIntent.EXTRA_LANGUAGE, "pt-BR");
                i.putExtra(RecognizerIntent.EXTRA_PROMPT, "Fale com o FreeCode");
                try { startActivityForResult(i, REQ_SPEECH); }
                catch (Exception e) { js("window.__voiceError && window.__voiceError()"); }
            });
        }
        // Modo Call: escuta continua sem abrir a tela do Google; a tela reinicia a
        // escuta a cada fim/erro (o reconhecedor do Android encerra por frase).
        // Nao grava audio: so devolve a transcricao (parcial e final).
        @JavascriptInterface
        public void listenContinuous() {
            runOnUiThread(() -> {
                if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO)
                        != PackageManager.PERMISSION_GRANTED) {
                    requestPermissions(new String[]{android.Manifest.permission.RECORD_AUDIO}, 7);
                    js("window.__callError && window.__callError('permissao')");
                    return;
                }
                if (recognizer == null) {
                    js("window.__callError && window.__callError('indisponivel')");
                    return;
                }
                Intent i = new Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH);
                i.putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL,
                        RecognizerIntent.LANGUAGE_MODEL_FREE_FORM);
                i.putExtra(RecognizerIntent.EXTRA_LANGUAGE, "pt-BR");
                i.putExtra(RecognizerIntent.EXTRA_PARTIAL_RESULTS, true);
                i.putExtra(RecognizerIntent.EXTRA_MAX_RESULTS, 1);
                try {
                    recognizer.cancel();
                    recognizer.startListening(i);
                } catch (Exception e) {
                    js("window.__callError && window.__callError('inicio')");
                }
            });
        }
        @JavascriptInterface
        public void stopListen() {
            runOnUiThread(() -> {
                if (recognizer != null) {
                    try { recognizer.cancel(); } catch (Exception ignored) { }
                }
            });
        }
        @JavascriptInterface
        public void shareText(String text) {
            runOnUiThread(() -> {
                try {
                    Intent i = new Intent(Intent.ACTION_SEND);
                    i.setType("text/plain");
                    i.putExtra(Intent.EXTRA_TEXT, text == null ? "" : text);
                    startActivity(Intent.createChooser(i, "Compartilhar"));
                } catch (Exception ignored) { }
            });
        }
        @JavascriptInterface
        public void openUrl(String url) {
            runOnUiThread(() -> {
                try {
                    startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
                } catch (Exception ignored) { }
            });
        }
        @JavascriptInterface
        public String appVersion() { return "0.9.1-beta"; }


        // ---- Notificacao local "Precisa de voce" (v0.9.0) ----
        // Sem servidor push: a tela sincroniza com o PC pareado por polling
        // (app aberto, mesma Wi-Fi) e chama aqui quando chega pendencia nova.
        // Android 13+ exige POST_NOTIFICATIONS; negada, fica so o aviso no app.
        @JavascriptInterface
        public String notificationStatus() {
            if (Build.VERSION.SDK_INT < 33) return "granted";
            return checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)
                    == PackageManager.PERMISSION_GRANTED ? "granted" : "denied";
        }
        @JavascriptInterface
        public String requestNotificationPermission() {
            if (Build.VERSION.SDK_INT < 33) return "granted";
            if (checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)
                    == PackageManager.PERMISSION_GRANTED) return "granted";
            runOnUiThread(() -> requestPermissions(
                    new String[]{android.Manifest.permission.POST_NOTIFICATIONS},
                    REQ_NOTIFICATIONS));
            return "requested";
        }
        @JavascriptInterface
        public String notifyPending(String title, String body, String tag) {
            try {
                if (Build.VERSION.SDK_INT >= 33
                        && checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)
                                != PackageManager.PERMISSION_GRANTED)
                    return "denied";
                NotificationManager nm = (NotificationManager)
                        getSystemService(Context.NOTIFICATION_SERVICE);
                if (nm == null) return "unsupported";
                if (Build.VERSION.SDK_INT >= 26) {
                    NotificationChannel channel = new NotificationChannel(
                            NOTIF_CHANNEL, "Precisa de você",
                            NotificationManager.IMPORTANCE_DEFAULT);
                    channel.setDescription("Aprovações, resultados e erros do PC pareado");
                    nm.createNotificationChannel(channel);
                }
                Intent open = new Intent(MainActivity.this, MainActivity.class);
                open.setFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP
                        | Intent.FLAG_ACTIVITY_CLEAR_TOP);
                PendingIntent pending = PendingIntent.getActivity(
                        MainActivity.this, 0, open,
                        PendingIntent.FLAG_UPDATE_CURRENT
                                | PendingIntent.FLAG_IMMUTABLE);
                Notification.Builder builder = Build.VERSION.SDK_INT >= 26
                        ? new Notification.Builder(MainActivity.this, NOTIF_CHANNEL)
                        : new Notification.Builder(MainActivity.this);
                Notification notification = builder
                        .setSmallIcon(android.R.drawable.stat_notify_chat)
                        .setContentTitle(title == null ? "FreeCode" : title)
                        .setContentText(body == null ? "" : body)
                        .setStyle(new Notification.BigTextStyle()
                                .bigText(body == null ? "" : body))
                        .setContentIntent(pending)
                        .setAutoCancel(true)
                        .build();
                int id = tag == null || tag.isEmpty() ? 9001
                        : 9000 + Math.abs(tag.hashCode() % 900);
                nm.notify(id, notification);
                return "sent";
            } catch (Exception e) {
                return "unsupported";
            }
        }

        // ---- Workspace de arquivos de verdade (armazenamento interno) ----
        // Tudo fica em filesDir/freecode-workspace/<escopo>/... e nenhum
        // caminho pode escapar dessa pasta (conferido pelo caminho canonico).
        private File wsRoot(String scope) {
            String sc = scope == null ? "guest" : scope.replaceAll("[^A-Za-z0-9_-]", "_");
            if (sc.isEmpty()) sc = "guest";
            File root = new File(new File(getFilesDir(), "freecode-workspace"), sc);
            if (!root.exists()) root.mkdirs();
            return root;
        }
        private File wsResolve(String scope, String rel) {
            try {
                File root = wsRoot(scope);
                String r = rel == null ? "" : rel.replace('\\', '/');
                File f = r.isEmpty() ? root : new File(root, r);
                String rootPath = root.getCanonicalPath();
                String path = f.getCanonicalPath();
                if (!path.equals(rootPath) && !path.startsWith(rootPath + File.separator))
                    return null;
                return f;
            } catch (Exception e) { return null; }
        }
        private String wsJson(boolean ok, String extra) {
            return "{\"ok\":" + ok + (extra == null || extra.isEmpty() ? "" : "," + extra) + "}";
        }
        @JavascriptInterface
        public String fsList(String scope, String rel) {
            File dir = wsResolve(scope, rel);
            JSONArray out = new JSONArray();
            if (dir == null || !dir.isDirectory()) return out.toString();
            File[] kids = dir.listFiles();
            if (kids == null) return out.toString();
            java.util.Arrays.sort(kids, (a, b) -> {
                if (a.isDirectory() != b.isDirectory()) return a.isDirectory() ? -1 : 1;
                return a.getName().compareToIgnoreCase(b.getName());
            });
            for (File k : kids) {
                try {
                    JSONObject o = new JSONObject();
                    o.put("name", k.getName());
                    o.put("dir", k.isDirectory());
                    o.put("size", k.isDirectory() ? 0 : k.length());
                    o.put("mtime", k.lastModified());
                    out.put(o);
                } catch (Exception ignored) { }
            }
            return out.toString();
        }
        @JavascriptInterface
        public String fsRead(String scope, String rel) {
            File f = wsResolve(scope, rel);
            if (f == null || !f.isFile()) return wsJson(false, "\"error\":\"nao existe\"");
            if (f.length() > 8 * 1024 * 1024)
                return wsJson(false, "\"error\":\"arquivo maior que 8 MB\"");
            try (InputStream in = new FileInputStream(f)) {
                ByteArrayOutputStream bos = new ByteArrayOutputStream();
                byte[] buf = new byte[16384]; int n;
                while ((n = in.read(buf)) > 0) bos.write(buf, 0, n);
                return wsJson(true, "\"size\":" + bos.size() + ",\"b64\":"
                        + JSONObject.quote(Base64.encodeToString(bos.toByteArray(), Base64.NO_WRAP)));
            } catch (Exception e) {
                return wsJson(false, "\"error\":" + JSONObject.quote(String.valueOf(e.getMessage())));
            }
        }
        @JavascriptInterface
        public String fsWrite(String scope, String rel, String b64) {
            File f = wsResolve(scope, rel);
            if (f == null || rel == null || rel.trim().isEmpty())
                return wsJson(false, "\"error\":\"caminho invalido\"");
            try {
                byte[] data = Base64.decode(b64 == null ? "" : b64, Base64.DEFAULT);
                if (data.length > 8 * 1024 * 1024)
                    return wsJson(false, "\"error\":\"arquivo maior que 8 MB\"");
                File parent = f.getParentFile();
                if (parent != null && !parent.exists()) parent.mkdirs();
                try (OutputStream out = new FileOutputStream(f)) { out.write(data); }
                return wsJson(true, "\"size\":" + data.length);
            } catch (Exception e) {
                return wsJson(false, "\"error\":" + JSONObject.quote(String.valueOf(e.getMessage())));
            }
        }
        @JavascriptInterface
        public String fsMkdir(String scope, String rel) {
            File f = wsResolve(scope, rel);
            if (f == null) return wsJson(false, "");
            return wsJson(f.isDirectory() || f.mkdirs(), "");
        }
        @JavascriptInterface
        public String fsDelete(String scope, String rel) {
            File f = wsResolve(scope, rel);
            if (f == null || rel == null || rel.trim().isEmpty())
                return wsJson(false, "");
            return wsJson(deleteRec(f), "");
        }
        private boolean deleteRec(File f) {
            if (f.isDirectory()) {
                File[] kids = f.listFiles();
                if (kids != null) for (File k : kids) deleteRec(k);
            }
            return f.delete();
        }
        @JavascriptInterface
        public String fsRename(String scope, String from, String to) {
            File a = wsResolve(scope, from);
            File b = wsResolve(scope, to);
            if (a == null || b == null || !a.exists() || b.exists())
                return wsJson(false, "");
            File parent = b.getParentFile();
            if (parent != null && !parent.exists()) parent.mkdirs();
            return wsJson(a.renameTo(b), "");
        }
        @JavascriptInterface
        public boolean fsExists(String scope, String rel) {
            File f = wsResolve(scope, rel);
            return f != null && f.exists();
        }
        // Copia o arquivo pra cache/shared e devolve a Uri content:// do
        // nosso provider (compartilhar/abrir sem expor o armazenamento interno).
        private Uri sharedUri(String scope, String rel, String displayName) {
            File src = wsResolve(scope, rel);
            if (src == null || !src.isFile()) return null;
            try {
                File dir = new File(getCacheDir(), "shared");
                if (!dir.exists()) dir.mkdirs();
                String name = (displayName == null || displayName.trim().isEmpty())
                        ? src.getName() : displayName.trim();
                name = name.replaceAll("[^A-Za-z0-9._-]", "_");
                File dst = new File(dir, name);
                try (InputStream in = new FileInputStream(src);
                     OutputStream out = new FileOutputStream(dst)) {
                    byte[] buf = new byte[16384]; int n;
                    while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
                }
                return Uri.parse("content://com.freecode.app.files/" + Uri.encode(name));
            } catch (Exception e) { return null; }
        }
        @JavascriptInterface
        public boolean shareFile(String scope, String rel, String mime) {
            Uri uri = sharedUri(scope, rel, null);
            if (uri == null) return false;
            runOnUiThread(() -> {
                try {
                    Intent i = new Intent(Intent.ACTION_SEND);
                    i.setType(mime == null || mime.isEmpty() ? "*/*" : mime);
                    i.putExtra(Intent.EXTRA_STREAM, uri);
                    i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                    startActivity(Intent.createChooser(i, "Compartilhar arquivo"));
                } catch (Exception ignored) { }
            });
            return true;
        }
        @JavascriptInterface
        public boolean shareBytes(String name, String mime, String b64) {
            try {
                byte[] data = Base64.decode(b64 == null ? "" : b64, Base64.DEFAULT);
                File dir = new File(getCacheDir(), "shared");
                if (!dir.exists()) dir.mkdirs();
                String safe = (name == null || name.trim().isEmpty() ? "arquivo" : name.trim())
                        .replaceAll("[^A-Za-z0-9._-]", "_");
                File dst = new File(dir, safe);
                try (OutputStream out = new FileOutputStream(dst)) { out.write(data); }
                Uri uri = Uri.parse("content://com.freecode.app.files/" + Uri.encode(safe));
                runOnUiThread(() -> {
                    try {
                        Intent i = new Intent(Intent.ACTION_SEND);
                        i.setType(mime == null || mime.isEmpty() ? "*/*" : mime);
                        i.putExtra(Intent.EXTRA_STREAM, uri);
                        i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                        startActivity(Intent.createChooser(i, "Compartilhar arquivo"));
                    } catch (Exception ignored) { }
                });
                return true;
            } catch (Exception e) { return false; }
        }
        @JavascriptInterface
        public boolean viewFile(String scope, String rel, String mime) {
            Uri uri = sharedUri(scope, rel, null);
            if (uri == null) return false;
            runOnUiThread(() -> {
                try {
                    Intent i = new Intent(Intent.ACTION_VIEW);
                    i.setDataAndType(uri, mime == null || mime.isEmpty() ? "*/*" : mime);
                    i.addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
                    startActivity(i);
                } catch (Exception e) {
                    jsCall("__fileError", "Nenhum app do celular abriu esse arquivo. "
                            + "Use Compartilhar ou Salvar em Downloads.");
                }
            });
            return true;
        }
        // Salvar em Downloads/onde a pessoa escolher (SAF, sem permissao extra).
        @JavascriptInterface
        public boolean saveBytesAs(String name, String mime, String b64) {
            try {
                pendingSaveBytes = Base64.decode(b64 == null ? "" : b64, Base64.DEFAULT);
            } catch (Exception e) { return false; }
            pendingSaveName = name == null || name.trim().isEmpty() ? "arquivo" : name.trim();
            final String type = mime == null || mime.isEmpty() ? "*/*" : mime;
            runOnUiThread(() -> {
                try {
                    Intent i = new Intent(Intent.ACTION_CREATE_DOCUMENT);
                    i.addCategory(Intent.CATEGORY_OPENABLE);
                    i.setType(type);
                    i.putExtra(Intent.EXTRA_TITLE, pendingSaveName);
                    startActivityForResult(i, REQ_SAVE_AS);
                } catch (Exception e) {
                    jsCall("__fileError", "O seletor de salvar nao abriu neste aparelho.");
                }
            });
            return true;
        }
    }

    private void js(String code) {
        runOnUiThread(() -> web.evaluateJavascript(code, null));
    }

    private void jsCall(String fn, String arg) {
        js("window." + fn + " && window." + fn + "(" + JSONObject.quote(arg) + ")");
    }

    private void setupRecognizer() {
        if (!SpeechRecognizer.isRecognitionAvailable(this)) return;
        recognizer = SpeechRecognizer.createSpeechRecognizer(this);
        recognizer.setRecognitionListener(new RecognitionListener() {
            @Override public void onReadyForSpeech(Bundle params) { }
            @Override public void onBeginningOfSpeech() { }
            @Override public void onRmsChanged(float rmsdB) { }
            @Override public void onBufferReceived(byte[] buffer) { }
            @Override public void onEndOfSpeech() { js("window.__callEnd && window.__callEnd()"); }
            @Override public void onError(int error) {
                String code = error == SpeechRecognizer.ERROR_INSUFFICIENT_PERMISSIONS
                        ? "permissao" : String.valueOf(error);
                jsCall("__callError", code);
            }
            @Override public void onResults(Bundle results) {
                ArrayList<String> list =
                        results.getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (list != null && !list.isEmpty()) jsCall("__callFinal", list.get(0));
                else js("window.__callEnd && window.__callEnd()");
            }
            @Override public void onPartialResults(Bundle partialResults) {
                ArrayList<String> list = partialResults
                        .getStringArrayList(SpeechRecognizer.RESULTS_RECOGNITION);
                if (list != null && !list.isEmpty()) jsCall("__callPartial", list.get(0));
            }
            @Override public void onEvent(int eventType, Bundle params) { }
        });
    }

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        tts = new TextToSpeech(this, status -> {
            if (status == TextToSpeech.SUCCESS) {
                tts.setLanguage(new Locale("pt", "BR"));
                tts.setOnUtteranceProgressListener(new UtteranceProgressListener() {
                    @Override public void onStart(String utteranceId) { }
                    @Override public void onDone(String utteranceId) {
                        if ("fccall".equals(utteranceId))
                            js("window.__ttsDone && window.__ttsDone()");
                    }
                    @Override public void onError(String utteranceId) {
                        if ("fccall".equals(utteranceId))
                            js("window.__ttsDone && window.__ttsDone()");
                    }
                });
            }
        });
        setupRecognizer();
        web = new WebView(this);
        WebSettings s = web.getSettings();
        s.setJavaScriptEnabled(true);
        s.setDomStorageEnabled(true);
        s.setMediaPlaybackRequiresUserGesture(false);
        // Controle remoto fala com o PC em http na rede local (usesCleartextTraffic no manifest).
        s.setMixedContentMode(WebSettings.MIXED_CONTENT_ALWAYS_ALLOW);
        web.setWebViewClient(new WebViewClient() {
            // Links externos (ex.: baixar APK novo) abrem no navegador do sistema;
            // instalar continua pedindo a confirmacao do usuario no Android.
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                String url = request.getUrl().toString();
                if (url.startsWith("http://") || url.startsWith("https://")) {
                    try {
                        startActivity(new Intent(Intent.ACTION_VIEW, Uri.parse(url)));
                        return true;
                    } catch (Exception ignored) { }
                }
                return false;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            // Sem isto, <input type="file"> (imagem da galeria) nao abre nada no Android.
            @Override
            public boolean onShowFileChooser(WebView view, ValueCallback<Uri[]> callback,
                    FileChooserParams params) {
                if (fileCallback != null) fileCallback.onReceiveValue(null);
                fileCallback = callback;
                try {
                    startActivityForResult(params.createIntent(), REQ_FILE);
                    return true;
                } catch (Exception e) {
                    fileCallback = null;
                    return false;
                }
            }
        });
        web.addJavascriptInterface(new Bridge(), "AndroidBridge");
        web.setBackgroundColor(0xFF0D0D0F);
        setContentView(web);
        web.loadUrl("file:///android_asset/www/index.html");
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == REQ_FILE) {
            if (fileCallback != null) {
                fileCallback.onReceiveValue(
                        WebChromeClient.FileChooserParams.parseResult(resultCode, data));
                fileCallback = null;
            }
            return;
        }
        if (requestCode == REQ_SAVE_AS) {
            if (resultCode == RESULT_OK && data != null && data.getData() != null
                    && pendingSaveBytes != null) {
                try (OutputStream out = getContentResolver().openOutputStream(data.getData())) {
                    if (out != null) out.write(pendingSaveBytes);
                    jsCall("__fileSaved", pendingSaveName);
                } catch (Exception e) {
                    jsCall("__fileError", "Nao consegui salvar o arquivo: " + e.getMessage());
                }
            }
            pendingSaveBytes = null;
            return;
        }
        if (requestCode == REQ_SPEECH && resultCode == RESULT_OK && data != null) {
            ArrayList<String> results =
                    data.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS);
            if (results != null && !results.isEmpty()) {
                jsCall("__voiceResult", results.get(0));
            }
        }
    }

    @Override
    public void onRequestPermissionsResult(int requestCode, String[] permissions,
            int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQ_NOTIFICATIONS) {
            boolean granted = grantResults.length > 0
                    && grantResults[0] == PackageManager.PERMISSION_GRANTED;
            jsCall("__notifPermission", granted ? "granted" : "denied");
        }
    }

    @Override
    public void onBackPressed() {
        js("window.__back && window.__back()");
    }

    @Override
    protected void onDestroy() {
        if (recognizer != null) { recognizer.destroy(); recognizer = null; }
        if (tts != null) { tts.stop(); tts.shutdown(); }
        super.onDestroy();
    }

    // Provider minimo: serve so os arquivos que o app copiou pra cache/shared
    // (compartilhar/abrir). Nome sanitizado, sem caminho, leitura apenas.
    public static class FilesProvider extends ContentProvider {
        private File fileFor(Uri uri) {
            String name = uri.getLastPathSegment();
            if (name == null) return null;
            name = name.replaceAll("[^A-Za-z0-9._-]", "_");
            if (name.isEmpty() || name.equals(".") || name.equals("..")) return null;
            return new File(new File(getContext().getCacheDir(), "shared"), name);
        }
        @Override public boolean onCreate() { return true; }
        @Override public String getType(Uri uri) {
            String name = uri.getLastPathSegment();
            String ext = "";
            if (name != null && name.contains("."))
                ext = name.substring(name.lastIndexOf('.') + 1).toLowerCase(Locale.US);
            String mime = MimeTypeMap.getSingleton().getMimeTypeFromExtension(ext);
            return mime == null ? "application/octet-stream" : mime;
        }
        @Override public Cursor query(Uri uri, String[] projection, String selection,
                String[] selectionArgs, String sortOrder) {
            File f = fileFor(uri);
            MatrixCursor c = new MatrixCursor(
                    new String[]{OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE});
            if (f != null && f.isFile())
                c.addRow(new Object[]{f.getName(), f.length()});
            return c;
        }
        @Override public ParcelFileDescriptor openFile(Uri uri, String mode)
                throws java.io.FileNotFoundException {
            File f = fileFor(uri);
            if (f == null || !f.isFile())
                throw new java.io.FileNotFoundException(String.valueOf(uri));
            return ParcelFileDescriptor.open(f, ParcelFileDescriptor.MODE_READ_ONLY);
        }
        @Override public Uri insert(Uri uri, ContentValues values) { return null; }
        @Override public int delete(Uri uri, String selection, String[] args) { return 0; }
        @Override public int update(Uri uri, ContentValues values, String selection,
                String[] args) { return 0; }
    }
}
