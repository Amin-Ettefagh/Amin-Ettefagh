import copy, random, unittest
import play


class Game(unittest.TestCase):
    def test_bad_moves_change_nothing(self):
        for title, user in (("c4|8", "a"), ("c4|1; rm", "a"), ("c4|", "a"), ("c4|1", "a](http://x)")):
            s = play.new()
            play.drop(s, title, user)
            self.assertEqual(s, play.new())

    def test_full_column(self):
        s = play.new()
        s["board"][0] = [1, 2, 1, 2, 1, 2]
        before = copy.deepcopy(s)
        self.assertIn("full", play.drop(s, "c4|1", "a"))
        self.assertEqual(s, before)

    def test_bot_blocks_and_wins(self):
        s = play.new()
        s["board"] = [[1], [1], [], [], [], [], []]
        play.drop(s, "c4|3", "a")
        self.assertEqual(s["board"][3], [play.BOT])
        s["board"] = [[2], [2], [2], [], [1], [1], []]
        play.drop(s, "c4|7", "a")
        self.assertEqual(s["bot"], 1)

    def test_visitor_win_is_counted(self):
        s = play.new()
        s["board"] = [[1], [1], [1], [], [2], [2], []]
        self.assertIn("won", play.drop(s, "c4|4", "someone"))
        self.assertEqual((s["you"], sum(map(len, s["board"]))), (1, 0))

    def test_random_games_finish(self):
        play.DEPTH, rnd, s = 2, random.Random(1), play.new()
        for _ in range(300):
            x = rnd.choice([i for i in range(play.W) if len(s["board"][i]) < play.H])
            play.drop(s, f"c4|{x + 1}", "a")
        self.assertEqual(s["moves"], 300)
        self.assertGreater(s["you"] + s["bot"] + s["draw"], 10)


if __name__ == "__main__":
    unittest.main()
