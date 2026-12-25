package com.freecode.app;

import android.app.Activity;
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
        public String appVersion() { return "0.6.0-beta"; }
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
        if (requestCode == REQ_SPEECH && resultCode == RESULT_OK && data != null) {
            ArrayList<String> results =
                    data.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS);
            if (results != null && !results.isEmpty()) {
                jsCall("__voiceResult", results.get(0));
            }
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
}
