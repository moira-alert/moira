package bleve

import (
	"testing"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/moira-alert/moira"
	"github.com/moira-alert/moira/index/fixtures"
	"github.com/moira-alert/moira/index/mapping"
)

func TestTriggerIndex_Search(t *testing.T) {
	var newIndex *TriggerIndex

	t.Cleanup(func() {
		if newIndex != nil {
			_ = newIndex.Close()
		}
	})

	var err error

	var count int64

	triggerMapping := mapping.BuildIndexMapping(mapping.Trigger{})

	triggerTestCases := fixtures.IndexedTriggerTestCases

	triggerChecksPointers := triggerTestCases.ToTriggerChecks()

	Convey("First of all, create and fill index", t, func() {
		newIndex, err = CreateTriggerIndex(triggerMapping)
		So(newIndex, ShouldHaveSameTypeAs, &TriggerIndex{})
		So(err, ShouldBeNil)

		count, err = newIndex.GetCount()
		So(count, ShouldBeZeroValue)
		So(err, ShouldBeNil)

		err = newIndex.Write(triggerChecksPointers)
		So(err, ShouldBeNil)

		count, err = newIndex.GetCount()
		So(count, ShouldEqual, int64(32))
		So(err, ShouldBeNil)
	})

	Convey("Search for triggers without pagination", t, func() {
		searchOptions := moira.SearchOptions{
			Page:         0,
			Size:         50,
			OnlyProblems: false,
			Tags:         make([]string, 0),
			SearchString: "",
			CreatedBy:    "",
			TeamID:       "",
		}

		Convey("No tags, no searchString, onlyErrors = false, without createdBy", func() {
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString))
			So(count, ShouldEqual, 32)
			So(err, ShouldBeNil)
		})

		Convey("No tags, no searchString, onlyErrors = false, size = -1 (must return all triggers)", func() {
			searchOptions.Size = -1
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString))
			So(count, ShouldEqual, 32)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true", func() {
			searchOptions.Size = 50
			searchOptions.OnlyProblems = true
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[:30])
			So(count, ShouldEqual, 30)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags", func() {
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"encounters", "Kobold"}
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[1:3])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, several tags", func() {
			searchOptions.OnlyProblems = false
			searchOptions.Tags = []string{"Something-extremely-new"}
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[30:])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("Empty list should be", func() {
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"Something-extremely-new"}
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldBeEmpty)
			So(count, ShouldBeZeroValue)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, no tags, several text terms", func() {
			searchOptions.OnlyProblems = true
			searchOptions.Tags = make([]string, 0)
			searchOptions.SearchString = "dragonshield medium"
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[2:3])
			So(count, ShouldEqual, 1)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags, several text terms", func() {
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"traps"}
			searchOptions.SearchString = "deadly" //nolint

			deadlyTraps := []int{10, 14, 18, 19}

			deadlyTrapsSearchResults := make([]*moira.SearchResult, 0)
			for _, ind := range deadlyTraps {
				deadlyTrapsSearchResults = append(deadlyTrapsSearchResults, triggerTestCases.ToSearchResults(searchOptions.SearchString)[ind])
			}

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, deadlyTrapsSearchResults)
			So(count, ShouldEqual, 4)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, no tags, no terms, with createdBy", func() {
			searchOptions.OnlyProblems = false
			searchOptions.Tags = make([]string, 0)
			searchOptions.SearchString = ""
			searchOptions.CreatedBy = "test"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[0:4])
			So(count, ShouldEqual, 4)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, one tag, no terms, with createdBy", func() {
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"shadows"}
			searchOptions.SearchString = ""
			searchOptions.CreatedBy = "tarasov.da"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[14:16])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags, one text term, with createdBy", func() {
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"Coldness", "Dark"}
			searchOptions.SearchString = "deadly"
			searchOptions.CreatedBy = "tarasov.da"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[18:19])
			So(count, ShouldEqual, 1)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags, no text, with EMPTY createdBy", func() {
			searchOptions.OnlyProblems = true
			searchOptions.SearchString = ""
			searchOptions.Tags = []string{"Darkness", "DND-generator"}
			searchOptions.CreatedBy = ""

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[5:7])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, no tags, no text, with EMPTY createdBy, with teamID", func() {
			searchOptions.OnlyProblems = false
			searchOptions.SearchString = ""
			searchOptions.Tags = make([]string, 0)
			searchOptions.CreatedBy = ""
			searchOptions.TeamID = "SuperTeam1"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[2:4])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, with tags, no text, with EMPTY createdBy, with teamID", func() {
			searchOptions.OnlyProblems = false
			searchOptions.SearchString = ""
			searchOptions.Tags = []string{"Kobold"}
			searchOptions.CreatedBy = ""
			searchOptions.TeamID = "SuperTeam1"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[2:3])
			So(count, ShouldEqual, 1)
			So(err, ShouldBeNil)
		})
	})

	Convey("Search for triggers with pagination", t, func() {
		searchOptions := moira.SearchOptions{
			Page:         0,
			Size:         10,
			OnlyProblems: false,
			Tags:         make([]string, 0),
			SearchString: "",
			CreatedBy:    "",
		}

		Convey("No tags, no searchString, onlyErrors = false, page -> 0, size -> 10", func() {
			searchResults, total, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[:10])
			So(total, ShouldEqual, 32)
			So(err, ShouldBeNil)
		})

		Convey("No tags, no searchString, onlyErrors = false, page -> 1, size -> 10", func() {
			searchOptions.Page = 1
			searchResults, total, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[10:20])
			So(total, ShouldEqual, 32)
			So(err, ShouldBeNil)
		})

		Convey("No tags, no searchString, onlyErrors = false, page -> 1, size -> 20", func() {
			searchOptions.Page = 1
			searchOptions.Size = 20
			searchResults, total, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[20:])
			So(total, ShouldEqual, 32)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags, several text terms, page -> 0, size 2", func() {
			searchOptions.Page = 0
			searchOptions.Size = 2
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"traps"}
			searchOptions.SearchString = "deadly"

			deadlyTraps := []int{10, 14, 18, 19}

			deadlyTrapsSearchResults := make([]*moira.SearchResult, 0)
			for _, ind := range deadlyTraps {
				deadlyTrapsSearchResults = append(deadlyTrapsSearchResults, triggerTestCases.ToSearchResults(searchOptions.SearchString)[ind])
			}

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, deadlyTrapsSearchResults[:2])
			So(count, ShouldEqual, 4)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags, several text terms, page -> 1, size 10", func() {
			searchOptions.Page = 1
			searchOptions.Size = 10
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"traps"}
			searchOptions.SearchString = "deadly"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldBeEmpty)
			So(count, ShouldEqual, 4)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = true, several tags, no terms, with createdBy, page -> 0, size 2", func() {
			searchOptions.Page = 0
			searchOptions.Size = 2
			searchOptions.OnlyProblems = true
			searchOptions.Tags = []string{"Human", "NPCs"}
			searchOptions.SearchString = ""
			searchOptions.CreatedBy = "internship2023"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[22:24])
			So(count, ShouldEqual, 4)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, one tags, no terms, with createdBy, page -> 0, size 5", func() {
			searchOptions.Page = 0
			searchOptions.Size = 5
			searchOptions.OnlyProblems = false
			searchOptions.Tags = []string{"Something-extremely-new"}
			searchOptions.SearchString = ""
			searchOptions.CreatedBy = "internship2023"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[30:32])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, no tags, no terms, with EMPTY createdBy, page -> 0, size 3", func() {
			searchOptions.Page = 0
			searchOptions.Size = 3
			searchOptions.OnlyProblems = false
			searchOptions.Tags = []string{}
			searchOptions.SearchString = ""
			searchOptions.CreatedBy = ""

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[0:3])
			So(count, ShouldEqual, 32)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, no tags, no text, with EMPTY createdBy, with teamID, page -> 0, size 3", func() {
			searchOptions.Page = 0
			searchOptions.Size = 3
			searchOptions.OnlyProblems = false
			searchOptions.SearchString = ""
			searchOptions.Tags = make([]string, 0)
			searchOptions.CreatedBy = ""
			searchOptions.TeamID = "SuperTeam1"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[2:4])
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, with tags, no text, with EMPTY createdBy, with teamID, page -> 0, size 3", func() {
			searchOptions.Page = 0
			searchOptions.Size = 3
			searchOptions.OnlyProblems = false
			searchOptions.SearchString = ""
			searchOptions.Tags = []string{"Kobold"}
			searchOptions.CreatedBy = ""
			searchOptions.TeamID = "SuperTeam1"

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[2:3])
			So(count, ShouldEqual, 1)
			So(err, ShouldBeNil)
		})
	})

	Convey("Search for triggers by description", t, func() {
		searchOptions := moira.SearchOptions{
			Page:         0,
			Size:         50,
			OnlyProblems: false,
			Tags:         make([]string, 0),
			SearchString: "",
			CreatedBy:    "",
		}

		Convey("OnlyErrors = false, search by name and description, 0 results", func() {
			searchOptions.SearchString = "life female druid"
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldBeEmpty)
			So(count, ShouldEqual, 0)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, search by name and description, 3 results", func() {
			searchOptions.SearchString = "easy"
			easy := []int{4, 9, 30, 31}

			easySearchResults := make([]*moira.SearchResult, 0)
			for _, ind := range easy {
				easySearchResults = append(easySearchResults, triggerTestCases.ToSearchResults(searchOptions.SearchString)[ind])
			}

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, easySearchResults)
			So(count, ShouldEqual, 4)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, search by name and description, 1 result", func() {
			searchOptions.SearchString = "little monster"
			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, triggerTestCases.ToSearchResults(searchOptions.SearchString)[4:5])
			So(count, ShouldEqual, 1)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, search by description and tags, 2 results", func() {
			searchOptions.SearchString = "mama"
			searchOptions.Tags = []string{"traps"}

			mamaTraps := []int{11, 19}

			mamaTrapsSearchResults := make([]*moira.SearchResult, 0)
			for _, ind := range mamaTraps {
				mamaTrapsSearchResults = append(mamaTrapsSearchResults, triggerTestCases.ToSearchResults(searchOptions.SearchString)[ind])
			}

			searchResults, count, err := newIndex.Search(searchOptions)
			So(searchResults, ShouldResemble, mamaTrapsSearchResults)
			So(count, ShouldEqual, 2)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, search by description, no tags, with createdBy, 3 results", func() {
			searchOptions.SearchString = "mama"
			searchOptions.Tags = make([]string, 0)
			searchOptions.CreatedBy = "monster"

			_, count, err := newIndex.Search(searchOptions)
			So(count, ShouldEqual, 3)
			So(err, ShouldBeNil)
		})

		Convey("OnlyErrors = false, search by description, no tags, with EMPTY createdBy, 1 result", func() {
			searchOptions.SearchString = "little monster"
			searchOptions.Tags = make([]string, 0)
			searchOptions.CreatedBy = ""

			_, count, err := newIndex.Search(searchOptions)
			So(count, ShouldEqual, 1)
			So(err, ShouldBeNil)
		})
	})
}

func TestStringsManipulations(t *testing.T) {
	Convey("Test escape symbols", t, func() {
		So(escapeString("12345"), ShouldResemble, "12345")
		So(escapeString("abcdefghijklmnop QRSTUVWXYZ"), ShouldResemble, "abcdefghijklmnop QRSTUVWXYZ")
		So(escapeString("I'm gonna use some.Bad.symbols.here. !!! Here we GO!!! (yeap, I mean it]"), ShouldResemble, "I m gonna use some Bad symbols here      Here we GO     yeap  I mean it ")
		So(escapeString(`+-=&|><!(){}[]^"'~*?\/`), ShouldResemble, "                      ")
	})

	Convey("Test split strings with symbols to escape", t, func() {
		So(splitStringToTerms("I.want.to.break:free!"), ShouldResemble, []string{"I", "want", "to", "break", "free"})
		So(splitStringToTerms("I;want-to,break_free!"), ShouldResemble, []string{"I", "want", "to", "break", "free"})
		So(splitStringToTerms(`I>want<to/break\free from&your@lies`), ShouldResemble, []string{"I", "want", "to", "break", "free", "from", "your", "lies"})
		So(splitStringToTerms(`(You)'[re] {so} "self" 'satisfied' |I| \don't/ ~need~ *you*`), ShouldResemble,
			[]string{"You", "re", "so", "self", "satisfied", "I", "don", "t", "need", "you"})
	})

	Convey("Test to split string in different languages", t, func() {
		So(splitStringToTerms("Привет, мир!"), ShouldResemble, []string{"Привет", "мир"})
		So(splitStringToTerms("Chào thế giới!"), ShouldResemble, []string{"Chào", "thế", "giới"})
		So(splitStringToTerms("ሰላም ልዑል!"), ShouldResemble, []string{"ሰላም", "ልዑል"})
		So(splitStringToTerms("Բարեւ աշխարհ!"), ShouldResemble, []string{"Բարեւ", "աշխարհ"})
		So(splitStringToTerms("ওহে বিশ্ব!"), ShouldResemble, []string{"ওহে", "বিশ্ব"})
		So(splitStringToTerms("你好 世界!"), ShouldResemble, []string{"你好", "世界"})
		So(splitStringToTerms("Γειά σου Κόσμε!"), ShouldResemble, []string{"Γειά", "σου", "Κόσμε"})
		So(splitStringToTerms("હેલો વર્લ્ડ!"), ShouldResemble, []string{"હેલો", "વર્લ્ડ"})
		So(splitStringToTerms("नमस्ते दुनिया!"), ShouldResemble, []string{"नमस्ते", "दुनिया"})
		So(splitStringToTerms("Გამარჯობა მსოფლიო!"), ShouldResemble, []string{"Გამარჯობა", "მსოფლიო"})
		So(splitStringToTerms("こんにちは世界!"), ShouldResemble, []string{"こんにちは世界"})
	})
}
