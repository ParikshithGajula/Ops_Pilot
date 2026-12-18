import ai, json, io, time, unittest
from unittest.mock import patch
from sklearn.metrics import f1_score, accuracy_score

class ModelTests(unittest.TestCase):
    def test_grounding(self):
        body=ai.articles["Billing"]
        for quote,expected in [("Refund processed",body),(body,"Thanks for reaching out. "+body)]:
            args=json.dumps({"quote":quote,"greeting":"Thanks for reaching out. "})
            response={"choices":[{"message":{"tool_calls":[{"function":{"arguments":args}}]}}]}
            with patch("urllib.request.urlopen",return_value=io.BytesIO(json.dumps(response).encode())):
                self.assertEqual(ai.generate("refund",body,"test"),expected)

    def test_retrieval(self):
        for query,label in [("webhook failed","Webhook"),("CSV report export","Export")]:
            title,body=ai.retrieve(query,"Technical" if label=="Webhook" else "General")
            self.assertEqual(title,label)
            self.assertEqual(body,ai.articles[title])
        with patch.object(ai.cache,"get",side_effect=ai.redis.ConnectionError()),patch.object(ai.cache,"setex",side_effect=ai.redis.ConnectionError()):
            self.assertEqual(ai.retrieve("webhook failed","Technical")[0],"Webhook")

    def test_classification(self):
        examples=["refund my payment","reset my password","webhook timeout","getting started guide","invoice for card","sign in failed","server outage","export data","why did you debit me","lost account credentials","integration throws an exception","where are tutorials"]
        labels=["Billing","Access","Technical","General"]*3
        start=time.perf_counter()
        pred=ai.intent.predict(examples)
        print("n=12 accuracy=%.3f macro F1=%.3f batch ms=%.2f"%(accuracy_score(labels,pred),f1_score(labels,pred,average="macro"),1000*(time.perf_counter()-start)))
        self.assertEqual(list(pred[:4]),labels[:4])
        self.assertEqual(ai.tone.predict(["frustrated angry"])[0],"Negative")
unittest.main()